package main

// A client-provided name or pid is not readiness proof. Require the actual
// kernel-identified Quickshell descendant to serve the public Oni surface.
func (d *daemon) uiReady() bool {
	if d.oni != nil {
		d.oni.mu.Lock()
		enabled := d.oni.enabled
		broker := d.oni.startListener != nil
		d.oni.mu.Unlock()
		if enabled && !broker {
			return false
		}
	}
	busReg.mu.Lock()
	defer busReg.mu.Unlock()
	for _, conn := range busReg.conns {
		if conn.d == d && conn.serving["oni"] && d.supervisesQuickshell(conn.peer) {
			return true
		}
	}
	return false
}
