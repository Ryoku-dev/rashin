package main

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"strings"
	"time"

	"github.com/godbus/dbus/v5"
)

// These are the topic shapes the extracted trigger engine consumes. Subscribe
// before taking snapshots so no edge is lost; unrelated system-bus traffic
// never causes a fresh set of property reads.
func (d *daemon) startPresence() {
	presence := d.registerTopic("presence")
	battery := d.registerTopic("battery")
	network := d.registerTopic("network")
	runtimeLocked.Store(true)
	publish := func(topic *stateTopic, value any) { data, _ := json.Marshal(value); topic.publish(data) }
	conn, err := dbus.ConnectSystemBus()
	if err != nil {
		log.Printf("Oni event sources: %v", err)
		return
	}
	signals := make(chan *dbus.Signal, 64)
	conn.Signal(signals)
	services := []string{"org.freedesktop.login1", "org.freedesktop.UPower", "org.freedesktop.NetworkManager"}
	for _, service := range services {
		if err = conn.AddMatchSignal(dbus.WithMatchSender(service), dbus.WithMatchInterface("org.freedesktop.DBus.Properties")); err != nil {
			log.Printf("Oni event source: %v", err)
		}
		if err = conn.AddMatchSignal(dbus.WithMatchSender("org.freedesktop.DBus"), dbus.WithMatchInterface("org.freedesktop.DBus"), dbus.WithMatchMember("NameOwnerChanged"), dbus.WithMatchArg(0, service)); err != nil {
			log.Printf("Oni event source: %v", err)
		}
	}
	if err = conn.AddMatchSignal(dbus.WithMatchSender("org.freedesktop.login1"), dbus.WithMatchInterface("org.freedesktop.login1.Manager"), dbus.WithMatchMember("PrepareForSleep")); err != nil {
		log.Printf("Oni sleep source: %v", err)
	}
	var session dbus.ObjectPath
	resolveSession := func(ctx context.Context) {
		manager := conn.Object("org.freedesktop.login1", "/org/freedesktop/login1")
		if id := os.Getenv("XDG_SESSION_ID"); id != "" {
			_ = manager.CallWithContext(ctx, "org.freedesktop.login1.Manager.GetSession", 0, id).Store(&session)
		}
		if session.IsValid() && session != "/" {
			return
		}
		_ = manager.CallWithContext(ctx, "org.freedesktop.login1.Manager.GetSessionByPID", 0, uint32(os.Getpid())).Store(&session)
		if session.IsValid() && session != "/" {
			return
		}
		// A user-service process can live outside the graphical session's cgroup.
		// login1's Display property identifies that user's actual display session.
		var user dbus.ObjectPath
		if manager.CallWithContext(ctx, "org.freedesktop.login1.Manager.GetUser", 0, uint32(os.Getuid())).Store(&user) != nil {
			return
		}
		var value dbus.Variant
		if conn.Object("org.freedesktop.login1", user).CallWithContext(ctx, "org.freedesktop.DBus.Properties.Get", 0, "org.freedesktop.login1.User", "Display").Store(&value) != nil {
			return
		}
		var display struct {
			Name string
			Path dbus.ObjectPath
		}
		if dbus.Store([]any{value.Value()}, &display) == nil {
			session = display.Path
		}
	}
	read := func(service string) {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		properties := func(name string, path dbus.ObjectPath, iface string) map[string]dbus.Variant {
			var values map[string]dbus.Variant
			_ = conn.Object(name, path).CallWithContext(ctx, "org.freedesktop.DBus.Properties.GetAll", 0, iface).Store(&values)
			return values
		}
		if service == "" || service == services[0] {
			if !session.IsValid() || session == "/" {
				resolveSession(ctx)
			}
			if session.IsValid() && session != "/" {
				props := properties(services[0], session, "org.freedesktop.login1.Session")
				if locked, ok := props["LockedHint"].Value().(bool); ok {
					locked = locked || d.sleep.sleepInProgress()
					runtimeLocked.Store(locked)
					publish(presence, map[string]any{"locked": locked, "sleeping": d.sleep.sleepInProgress()})
				} else {
					runtimeLocked.Store(true)
				}
			}
		}
		if service == "" || service == services[1] {
			power := properties(services[1], "/org/freedesktop/UPower", "org.freedesktop.UPower")
			device := properties(services[1], "/org/freedesktop/UPower/devices/DisplayDevice", "org.freedesktop.UPower.Device")
			pct, pctOK := device["Percentage"].Value().(float64)
			onBattery, acOK := power["OnBattery"].Value().(bool)
			present, presentOK := device["IsPresent"].Value().(bool)
			if pctOK && acOK && presentOK {
				publish(battery, map[string]any{"present": present, "pct": pct, "on_ac": !onBattery})
			}
		}
		if service == "" || service == services[2] {
			props := properties(services[2], "/org/freedesktop/NetworkManager", "org.freedesktop.NetworkManager")
			if connectivity, ok := props["Connectivity"].Value().(uint32); ok {
				publish(network, map[string]any{"connection": map[string]any{"online": connectivity == 4}})
			}
		}
	}
	read("")
	go func() {
		defer conn.Close()
		defer conn.RemoveSignal(signals)
		for {
			select {
			case <-d.quit:
				return
			case signal := <-signals:
				if signal == nil {
					return
				}
				switch signal.Name {
				case "org.freedesktop.login1.Manager.PrepareForSleep":
					if len(signal.Body) != 1 {
						continue
					}
					if sleeping, ok := signal.Body[0].(bool); ok {
						d.sleep.sleeping.Store(sleeping)
						if sleeping {
							runtimeLocked.Store(true)
							publish(presence, map[string]any{"locked": true, "sleeping": true})
						} else {
							read("")
						}
					}
				case "org.freedesktop.DBus.NameOwnerChanged":
					if len(signal.Body) == 3 {
						if service, ok := signal.Body[0].(string); ok {
							if service == services[0] {
								session = ""
							}
							read(service)
						}
					}
				case "org.freedesktop.DBus.Properties.PropertiesChanged":
					switch {
					case strings.HasPrefix(string(signal.Path), "/org/freedesktop/UPower"):
						read(services[1])
					case strings.HasPrefix(string(signal.Path), "/org/freedesktop/NetworkManager"):
						read(services[2])
					case signal.Path == session:
						read(services[0])
					}
				}
			}
		}
	}()
}
