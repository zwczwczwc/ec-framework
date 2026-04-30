import type { RuntimeDispatchClient } from './dispatch/dispatch_client.js'
import { HttpRuntimeDispatchClient } from './dispatch/http_dispatch_client.js'

export async function runCli(
  args: string[],
  client: RuntimeDispatchClient = new HttpRuntimeDispatchClient(process.env.RUNTIME_BASE_URL ?? 'http://localhost:8080'),
  writeLine: (line: string) => void = console.log,
): Promise<number> {
  const [command, value, extra] = args

  if (command === 'submit' && value) {
    let input: Record<string, unknown>
    try {
      input = JSON.parse(value) as Record<string, unknown>
    } catch {
      writeLine('Error: invalid JSON input')
      return 1
    }
    const result = await client.submitIngress(input)
    writeLine(JSON.stringify(result))
    return 0
  }

  if (command === 'query' && value) {
    const result = await client.queryIngressResult(value)
    writeLine(JSON.stringify(result))
    return 0
  }

  if (command === 'supplemental' && value && extra) {
    let payload: Record<string, unknown>
    try {
      payload = JSON.parse(extra) as Record<string, unknown>
    } catch {
      writeLine('Error: invalid JSON payload for supplemental input')
      return 1
    }
    const result = await client.submitSupplementalInput(value, payload)
    writeLine(JSON.stringify(result))
    return 0
  }

  if (command === 'cancel' && value) {
    const result = await client.cancelIngress(value)
    writeLine(JSON.stringify(result))
    return 0
  }

  writeLine('usage: submit <json> | query <task-id> | supplemental <task-id> <json> | cancel <task-id>')
  return 1
}

if (process.argv[1]?.endsWith('cli.js')) {
  const exitCode = await runCli(process.argv.slice(2))
  process.exit(exitCode)
}
