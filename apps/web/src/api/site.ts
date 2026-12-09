import { http } from './client'
import type {
  SiteAboutContent,
  SiteAdminView,
  SiteAppearance,
  SiteCompanionSettings,
  SiteDeployment,
  SiteFooterInput,
  SiteHomeContent,
  SitePublicView,
  SiteThanksContent,
  SiteThanksView,
  SiteVersionInput,
} from './types'

/** Public site configuration: branding, home content, footer, uptime and visits. */
export const getSite = () => http.get<SitePublicView>('/site')

/** Increment the visit counter and return the latest count (public, no login). */
export const recordSiteVisit = () => http.post<{ visitCount: number }>('/site/visit')

/** Admin read model: same shape as the public view (site.settings.manage). */
export const getAdminSite = () => http.get<SiteAdminView>('/admin/site')

/** Replace the whole home content; the body is SiteHomeContent itself (site.settings.manage). */
export const updateAdminSiteHome = (input: SiteHomeContent) =>
  http.put<SiteAdminView>('/admin/site/home', input)

/** Update the footer fields and running start date (site.settings.manage). */
export const updateAdminSiteFooter = (input: SiteFooterInput) =>
  http.put<SiteAdminView>('/admin/site/footer', input)

/** Update the shared appearance settings, currently the badge size. */
export const updateAdminSiteAppearance = (input: SiteAppearance) =>
  http.put<SiteAdminView>('/admin/site/appearance', input)

/** Public thanks page content and donation QR URL. */
export const getSiteThanks = () => http.get<SiteThanksView>('/site/thanks')

/** Public about page Markdown sections. */
export const getSiteAbout = () => http.get<SiteAboutContent>('/site/about')

/** Update the site version (site.settings.manage). */
export const updateAdminSiteVersion = (input: SiteVersionInput) =>
  http.put<SiteAdminView>('/admin/site/version', input)

/** Update thanks page copy and donors (site.settings.manage). */
export const updateAdminSiteThanks = (input: SiteThanksContent) =>
  http.put<SiteAdminView>('/admin/site/thanks', input)

/** Update the five about page Markdown sections (site.settings.manage). */
export const updateAdminSiteAbout = (input: SiteAboutContent) =>
  http.put<SiteAdminView>('/admin/site/about', input)

/** Upload or replace the donation QR image (site.settings.manage). */
export const uploadAdminSiteThanksQR = (file: File) => {
  const form = new FormData()
  form.append('file', file)
  return http.postForm<SiteAdminView>('/admin/site/thanks-qr', form)
}

/** Remove the donation QR image; idempotent when absent (site.settings.manage). */
export const deleteAdminSiteThanksQR = () => http.delete<SiteAdminView>('/admin/site/thanks-qr')

/** Read the site-wide companion defaults (site.settings.manage). */
export const getAdminSiteCompanion = () => http.get<SiteCompanionSettings>('/admin/site/companion')

/** Replace all five site-wide companion defaults (site.settings.manage). */
export const updateAdminSiteCompanion = (input: SiteCompanionSettings) =>
  http.put<SiteCompanionSettings>('/admin/site/companion', input)

/** Read deployment metadata (site.settings.manage). */
export const getAdminSiteDeployment = () => http.get<SiteDeployment>('/admin/site/deployment')

/** Save deployment domains/CDN/HTTPS/notes (site.settings.manage). */
export const updateAdminSiteDeployment = (input: SiteDeployment) =>
  http.put<SiteDeployment>('/admin/site/deployment', input)

/** Upload or replace the site logo as multipart/form-data (site.settings.manage). */
export const uploadAdminSiteLogo = (file: File) => {
  const form = new FormData()
  form.append('file', file)
  return http.postForm<SiteAdminView>('/admin/site/logo', form)
}

/** Remove the site logo; idempotent when absent (site.settings.manage). */
export const deleteAdminSiteLogo = () => http.delete<SiteAdminView>('/admin/site/logo')

/** Upload or replace the favicon as multipart/form-data (site.settings.manage). */
export const uploadAdminSiteFavicon = (file: File) => {
  const form = new FormData()
  form.append('file', file)
  return http.postForm<SiteAdminView>('/admin/site/favicon', form)
}

/** Remove the favicon; idempotent when absent (site.settings.manage). */
export const deleteAdminSiteFavicon = () => http.delete<SiteAdminView>('/admin/site/favicon')
