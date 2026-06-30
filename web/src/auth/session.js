// Thin wrapper over @clerk/clerk-js. Auth is enabled only when a publishable
// key is configured; otherwise the dashboard runs open for local development.
// (The API enforces auth independently, so "open" here only affects the UI.)
const key = import.meta.env.VITE_CLERK_PUBLISHABLE_KEY

export const authEnabled = !!key

let clerk = null

export async function initAuth() {
  if (!authEnabled) return { signedIn: true }
  const mod = await import('@clerk/clerk-js')
  const Clerk = mod.Clerk || mod.default
  clerk = new Clerk(key)
  await clerk.load()
  return { signedIn: !!clerk.user }
}

// getToken returns the current session JWT for the Authorization header, or null
// when auth is disabled.
export async function getToken() {
  if (!authEnabled || !clerk?.session) return null
  return clerk.session.getToken()
}

export function openSignIn() {
  clerk?.openSignIn()
}

export function signOut() {
  clerk?.signOut()
}

export function mountUserButton(el) {
  if (clerk && el) clerk.mountUserButton(el)
}

export function currentEmail() {
  return clerk?.user?.primaryEmailAddress?.emailAddress || ''
}
