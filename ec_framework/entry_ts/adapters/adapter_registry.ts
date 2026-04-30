import type { EntryAdapter } from './entry_adapter.js'

export interface EntryAdapterRegistry {
  register(adapter: EntryAdapter): void
  get(entryType: string): EntryAdapter | undefined
}
