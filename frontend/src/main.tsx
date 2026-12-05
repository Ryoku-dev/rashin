import { ArrowLeft, ArrowUp, CalendarDays, ClipboardList, FilePenLine, Plus, Search } from 'lucide-react';
import { useRef, useState, type KeyboardEvent } from 'react';
import { createRoot } from 'react-dom/client';
import Markdown from 'react-markdown';
import { Settings } from './Settings';
import { ageOf, titleOf, useWorkspace, type Preferences, type Thread } from './state';
import { Wing } from './Wing';
import './base.css';
import './threads.css';
import './settings.css';

const prompts = [
  { label: 'Plan the day', icon: CalendarDays, text: 'Help me plan the day around these priorities:\n\n' },
  { label: 'Research a topic', icon: Search, text: 'Help me research this topic:\n\n' },
  { label: 'Review a document', icon: ClipboardList, text: 'Review the following document for clarity and gaps:\n\n' },
  { label: 'Write a draft', icon: FilePenLine, text: 'Help me write a first draft for:\n\n' },
];

function Composer({ editor, text, setText, preferences, preview, setPreview, submit, existing }: {
  editor: React.RefObject<HTMLTextAreaElement | null>;
  text: string;
  setText: (text: string) => void;
  preferences: Preferences;
  preview: boolean;
  setPreview: (show: boolean) => void;
  submit: () => void;
  existing?: Thread;
}) {
  const showPreview = preferences.markdown && preview && Boolean(text.trim());
  const canSave = Boolean(text.trim()) && text !== existing?.text;
  function keyDown(event: KeyboardEvent<HTMLTextAreaElement>) {
    if (event.key !== 'Enter' || event.nativeEvent.isComposing || event.altKey || event.shiftKey) return;
    const modifier = event.ctrlKey || event.metaKey;
    if (modifier !== (preferences.shortcut === 'ctrl-enter')) return;
    event.preventDefault();
    if (!event.repeat && canSave) submit();
  }
  return <>
    <form className="composer cut" onSubmit={event => { event.preventDefault(); if (canSave) submit(); }}>
      {showPreview ? <div className="markdown-preview" aria-label="Markdown preview" tabIndex={0}>
        <Markdown skipHtml disallowedElements={['img']} components={{ a: ({ children }) => <span>{children}</span> }}>{text}</Markdown>
      </div> : <textarea ref={editor} placeholder="Ask anything" aria-label="Thread draft" value={text} onChange={event => setText(event.currentTarget.value)} onKeyDown={keyDown} />}
      <div className="composer-tools">
        <span className="composer-context">{existing ? 'Local draft' : 'No model connected'}</span>
        {preferences.markdown && Boolean(text.trim()) && <button type="button" className="text-button" onClick={() => setPreview(!showPreview)}>{showPreview ? 'Edit draft' : 'Preview'}</button>}
        <button className="save-button cut" type="submit" disabled={!canSave} title={existing ? 'Save draft' : 'Create thread'} aria-label={existing ? 'Save draft' : 'Create thread'}><ArrowUp size={19} /></button>
      </div>
    </form>
    {preferences.formattingHelp && <p className="format-help"><code>**bold**</code><code>_italic_</code><code>`code`</code><span>Shift + Enter for a new line</span></p>}
  </>;
}

function App() {
  const { data, error, save } = useWorkspace();
  const [activeID, setActiveID] = useState<string>();
  const [drafts, setDrafts] = useState<Record<string, string>>({});
  const [saved, setSaved] = useState(false);
  const [preview, setPreview] = useState(false);
  const editor = useRef<HTMLTextAreaElement>(null);
  const existing = data.threads.find(thread => thread.id === activeID);
  const draftKey = activeID || '';
  const text = drafts[draftKey] ?? existing?.text ?? '';
  function setDraft(next: string) {
    setSaved(false);
    setDrafts(previous => ({ ...previous, [draftKey]: next }));
  }
  function open(id?: string) {
    setSaved(false);
    setPreview(false);
    setActiveID(id);
  }
  function submit() {
    const thread = { id: existing?.id ?? crypto.randomUUID(), text, updatedAt: Date.now() };
    save({ ...data, threads: [thread, ...data.threads.filter(item => item.id !== thread.id)] });
    setDrafts(previous => { const next = { ...previous }; delete next[draftKey]; return next; });
    setActiveID(thread.id);
    setPreview(false);
    setSaved(true);
  }
  function usePrompt(prompt: string) {
    setPreview(false);
    setDraft(prompt);
    requestAnimationFrame(() => {
      editor.current?.focus();
      editor.current?.setSelectionRange(prompt.length, prompt.length);
    });
  }
  const now = Date.now();
  return <div className="app-shell">
    <header className="app-bar">
      {existing ? <button type="button" className="text-button bar-button" onClick={() => open()}><ArrowLeft size={17} />New thread</button> : <span className="current-page"><Plus size={16} />New thread</span>}
      <Settings preferences={data.preferences} change={preferences => save({ ...data, preferences })} />
    </header>
    <main className={existing ? 'workspace editing' : 'workspace start'}>
      <div className="workspace-column">
        {!existing && <Wing />}
        <section className="writing" aria-labelledby="thread-heading">
          <h1 id="thread-heading">{existing ? titleOf(existing.text) : 'What are we working on today?'}</h1>
          <Composer editor={editor} text={text} setText={setDraft} preferences={data.preferences} preview={preview} setPreview={setPreview} submit={submit} existing={existing} />
          {error && <p className="draft-feedback storage-error" role="alert">Rashin couldn’t save to this device. Keep the window open or copy your draft before closing it.</p>}
          {!error && existing && <p className="draft-feedback" role="status">{saved ? 'Saved on this device.' : text === existing.text ? 'Saved locally. Nothing has been sent.' : 'Unsaved changes.'}</p>}
          {!existing && <div className="prompt-list" aria-label="Prompt starters">
            {prompts.map(({ label, icon: Icon, text: prompt }) => <button className="prompt cut" key={label} type="button" onClick={() => usePrompt(text.trim() ? `${text.trimEnd()}\n\n${prompt}` : prompt)}><Icon size={16} />{label}</button>)}
          </div>}
        </section>
        <section className="recent" aria-labelledby="recent-heading">
          <h2 id="recent-heading">Recent threads</h2>
          {data.threads.length === 0 ? <p>Your saved drafts will appear here.</p> : <ul>
            {data.threads.map(thread => <li key={thread.id}><button type="button" className="thread-link" aria-current={thread.id === activeID ? 'page' : undefined} onClick={() => open(thread.id)}>
              <span>{titleOf(thread.text)}</span><time dateTime={new Date(thread.updatedAt).toISOString()}>{ageOf(thread.updatedAt, now)}</time>
            </button></li>)}
          </ul>}
        </section>
      </div>
    </main>
  </div>;
}

createRoot(document.getElementById('root')!).render(<App />);
