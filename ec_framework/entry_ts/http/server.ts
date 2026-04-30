import express from 'express'
import type { Request, Response, NextFunction } from 'express'
import { registerRoutes } from './routes.js'

const MAX_BODY_SIZE = '1mb'

export function createServer() {
  const app = express()
  app.use(express.json({ limit: MAX_BODY_SIZE }))
  registerRoutes(app)

  // Global error handler - must be last
  app.use((err: Error, _req: Request, res: Response, _next: NextFunction) => {
    if (err instanceof SyntaxError && 'status' in err && (err as { status?: number }).status === 400) {
      res.status(400).json({ error: 'Malformed JSON in request body' })
      return
    }
    if ((err as { type?: string }).type === 'entity.too.large') {
      res.status(413).json({ error: 'Request body too large' })
      return
    }
    res.status(500).json({ error: 'Internal server error' })
  })

  return app
}

if (process.env.NODE_ENV !== 'test') {
  const app = createServer()
  app.listen(3000)
}