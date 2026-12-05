import { Dialog } from '@base-ui/react/dialog';
import { Select } from '@base-ui/react/select';
import { Switch } from '@base-ui/react/switch';
import { Check, ChevronDown, ChevronRight, Info, MessagesSquare, Search, Settings2, X } from 'lucide-react';
import { useRef, useState, type ReactNode } from 'react';
import { version } from '../package.json';
import { defaultPreferences, type Preferences } from './state';

const pages = [
  { id: 'chat', title: 'Chat', icon: MessagesSquare, keywords: 'composer markdown preview save shortcut advanced formatting' },
  { id: 'about', title: 'About', icon: Info, keywords: 'version licenses ryoku wails local storage credits' },
] as const;
type Page = typeof pages[number]['id'];

function Group({ title, children }: { title: string; children: ReactNode }) {
  return <section className="settings-section"><h2>{title}</h2><div className="settings-group cut">{children}</div></section>;
}

function Row({ id, title, note, children }: { id: string; title: string; note?: string; children: ReactNode }) {
  return <div className="setting-row">
    <div><div className="setting-label" id={id}>{title}</div>{note && <div className="setting-note" id={`${id}-note`}>{note}</div>}</div>
    <div className="setting-control">{children}</div>
  </div>;
}

function Toggle({ id, checked, change }: { id: string; checked: boolean; change: (value: boolean) => void }) {
  return <Switch.Root className="switch" checked={checked} onCheckedChange={change} aria-labelledby={id} aria-describedby={`${id}-note`}>
    <Switch.Thumb className="switch-thumb" />
  </Switch.Root>;
}

const shortcuts = { enter: 'Enter', 'ctrl-enter': 'Ctrl + Enter' } as const;

function ChatSettings({ preferences, change }: { preferences: Preferences; change: (next: Preferences) => void }) {
  return <Group title="Composer">
    <Row id="markdown" title="Markdown preview" note="Show a Preview button in the composer to check formatting before saving.">
      <Toggle id="markdown" checked={preferences.markdown} change={markdown => change({ ...preferences, markdown })} />
    </Row>
    <Row id="shortcut" title="Save shortcut" note="Choose which key saves your draft and which inserts a new line.">
      <Select.Root items={shortcuts} value={preferences.shortcut} onValueChange={value => value && change({ ...preferences, shortcut: value })}>
        <Select.Trigger className="select-trigger cut" aria-labelledby="shortcut" aria-describedby="shortcut-note"><Select.Value /><Select.Icon><ChevronDown size={14} /></Select.Icon></Select.Trigger>
        <Select.Portal><Select.Positioner className="select-positioner" sideOffset={5} alignItemWithTrigger={false}>
          <Select.Popup className="select-popup cut"><Select.List>
            {Object.entries(shortcuts).map(([value, label]) => <Select.Item className="select-item" key={value} value={value}>
              <Select.ItemText>{label}</Select.ItemText><Select.ItemIndicator><Check size={15} /></Select.ItemIndicator>
            </Select.Item>)}
          </Select.List></Select.Popup>
        </Select.Positioner></Select.Portal>
      </Select.Root>
    </Row>
    <details className="settings-disclosure">
      <summary><ChevronRight size={16} />Advanced</summary>
      <Row id="format-help" title="Formatting hints" note="Show Markdown examples under the composer while you write.">
        <Toggle id="format-help" checked={preferences.formattingHelp} change={formattingHelp => change({ ...preferences, formattingHelp })} />
      </Row>
    </details>
  </Group>;
}

function AboutSettings() {
  return <>
    <section className="about-heading"><h1>Rashin</h1><p>A desktop space for your threads, from Ryoku-dev.</p></section>
    <Group title="Application">
      <Row id="version" title="Version"><span className="setting-value">{version}</span></Row>
      <Row id="thread-storage" title="Thread storage" note="Drafts and Chat preferences stay in this copy of Rashin. Nothing is sent to a model."><span className="setting-value">This device</span></Row>
    </Group>
    <Group title="Credits">
      <Row id="license" title="License"><span className="setting-value">GPL-3.0</span></Row>
      <Row id="art" title="Wing illustration"><span className="setting-value">Nous Research</span></Row>
      <Row id="reference" title="Settings reference"><span className="setting-value">T3 Code</span></Row>
    </Group>
  </>;
}

export function Settings({ preferences, change }: { preferences: Preferences; change: (next: Preferences) => void }) {
  const [open, setOpen] = useState(false);
  const [page, setPage] = useState<Page>('chat');
  const [query, setQuery] = useState('');
  const search = useRef<HTMLInputElement>(null);
  const selection = pages.find(p => p.id === page)!;
  const results = pages.filter(p => `${p.title} ${p.keywords}`.toLowerCase().includes(query.trim().toLowerCase()));
  const modified = Object.keys(defaultPreferences).some(key => preferences[key as keyof Preferences] !== defaultPreferences[key as keyof Preferences]);
  function navigate(to: Page) { setPage(to); setQuery(''); }
  return <Dialog.Root open={open} onOpenChange={next => { setOpen(next); if (!next) setQuery(''); }}>
    <Dialog.Trigger className="icon-button" title="Settings" aria-label="Settings"><Settings2 size={19} /></Dialog.Trigger>
    <Dialog.Portal>
      <Dialog.Backdrop className="settings-scrim" />
      <Dialog.Popup className="settings-modal cut" initialFocus={false} onKeyDown={event => {
        if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 'f') {
          event.preventDefault(); search.current?.focus();
        }
      }}>
        <Dialog.Title className="sr-only">Settings</Dialog.Title>
        <aside className="settings-rail">
          <form className="settings-search cut" onSubmit={event => { event.preventDefault(); if (results.length === 1) navigate(results[0].id); }}>
            <Search size={16} aria-hidden="true" /><input ref={search} aria-label="Find a settings section" placeholder="Search settings" type="search" value={query} onChange={ev => setQuery(ev.currentTarget.value)} />
          </form>
          <nav aria-label="Settings sections">
            {results.map(({ id, title, icon: Icon }) => <button className="settings-link" key={id} type="button" aria-current={page === id ? 'page' : undefined} onClick={() => navigate(id)}><Icon size={17} />{title}</button>)}
            {!results.length && <p className="settings-no-results" role="status">No matching sections.</p>}
          </nav>
        </aside>
        <header className="settings-header">
          <div className="settings-crumb"><span>Settings</span><span aria-hidden="true">/</span><strong>{selection.title}</strong></div>
          <div className="settings-actions">
            {modified && page === 'chat' && <button type="button" className="text-button" onClick={() => change(defaultPreferences)}>Restore defaults</button>}
            <Dialog.Close className="icon-button" aria-label="Close settings" title="Close settings"><X size={19} /></Dialog.Close>
          </div>
        </header>
        <div className="settings-body" key={page}>
          <div className="settings-content">
            {page === 'chat' ? <ChatSettings preferences={preferences} change={change} /> : <AboutSettings />}
          </div>
        </div>
      </Dialog.Popup>
    </Dialog.Portal>
  </Dialog.Root>;
}
