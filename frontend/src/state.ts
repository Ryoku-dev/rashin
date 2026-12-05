import { useState } from 'react';

export type Thread = { id: string; text: string; updatedAt: number };
export type Preferences = { markdown: boolean; shortcut: 'enter' | 'ctrl-enter'; formattingHelp: boolean };
export type Workspace = { threads: Thread[]; preferences: Preferences };

export const defaultPreferences: Preferences = { markdown: true, shortcut: 'enter', formattingHelp: false };
const empty: Workspace = { threads: [], preferences: defaultPreferences };
const storageKey = 'rashin.v2.workspace.v1';

function readWorkspace(): { data: Workspace; error: boolean } {
  try {
    const raw = localStorage.getItem(storageKey);
    if (!raw) return { data: empty, error: false };
    const value = JSON.parse(raw) as Partial<Workspace>;
    const preferences = value.preferences;
    return { data: {
      threads: Array.isArray(value.threads) ? value.threads : [],
      preferences: {
        markdown: preferences?.markdown !== false,
        shortcut: preferences?.shortcut === 'ctrl-enter' ? 'ctrl-enter' : 'enter',
        formattingHelp: preferences?.formattingHelp === true,
      },
    }, error: false };
  } catch {
    return { data: empty, error: true };
  }
}

export function useWorkspace() {
  const [workspace, setWorkspace] = useState(readWorkspace);
  function save(data: Workspace) {
    try {
      localStorage.setItem(storageKey, JSON.stringify(data));
      setWorkspace({ data, error: false });
    } catch {
      setWorkspace({ data, error: true });
    }
  }
  return { ...workspace, save };
}

export function titleOf(text: string) {
  return text.trim().split('\n', 1)[0].replace(/^#{1,6}\s+/, '').trim() || 'Untitled thread';
}

const dateFormat = new Intl.DateTimeFormat(undefined, { month: 'short', day: 'numeric' });
const relativeFormat = new Intl.RelativeTimeFormat(undefined, { numeric: 'auto', style: 'short' });

export function ageOf(timestamp: number, now: number) {
  const minutes = Math.max(0, Math.floor((now - timestamp) / 60_000));
  if (minutes === 0) return 'Just now';
  if (minutes < 60) return relativeFormat.format(-minutes, 'minute');
  if (minutes < 1440) return relativeFormat.format(-Math.floor(minutes / 60), 'hour');
  return dateFormat.format(timestamp);
}
