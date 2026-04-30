export interface IdentityResolver {
  resolve(sourceIdentity: string): Promise<Record<string, unknown>>
}
