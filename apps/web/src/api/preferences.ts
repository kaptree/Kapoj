import { http } from './client'
import type { UserPreferences, UserPreferencesInput } from './types'

export const getPreferences = () => http.get<UserPreferences>('/users/me/preferences')

export const updatePreferences = (input: UserPreferencesInput) =>
  http.put<UserPreferences>('/users/me/preferences', input)
