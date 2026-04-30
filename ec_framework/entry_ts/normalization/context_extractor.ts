export interface ContextExtractor {
  extract(input: Record<string, unknown>): Record<string, unknown>
}
