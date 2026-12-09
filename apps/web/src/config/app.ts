/**
 * Version shown in the sidebar, auth layout, home status card and site preview.
 * Set `VITE_APP_VERSION` at build time; the milestone fallback keeps local builds stable.
 */
export const APP_VERSION = (import.meta.env.VITE_APP_VERSION ?? 'M4-C').trim() || 'M4-C'
