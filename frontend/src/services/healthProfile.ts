import api from './api'

export type Gender = 'male' | 'female'
export type ActivityLevel = 'sedentary' | 'light' | 'moderate' | 'active' | 'very_active'
export type NutritionGoal = 'lose' | 'maintain' | 'gain'

export interface HealthProfileInput {
  gender: Gender
  age: number
  height_cm: number
  weight_kg: number
  activity_level: ActivityLevel
  goal: NutritionGoal
}

export interface DailyNutritionTarget {
  calories: number
  protein_g: number
  fat_g: number
  carbs_g: number
}

export interface HealthProfile extends HealthProfileInput {
  user_id: number
}

export interface HealthProfileResponse {
  profile: HealthProfile
  daily_target: DailyNutritionTarget
}

export const healthProfileService = {
  get: async (): Promise<HealthProfileResponse> => {
    const response = await api.get<{ data: HealthProfileResponse }>('/api/v1/health-profile')
    return response.data.data
  },

  upsert: async (input: HealthProfileInput): Promise<HealthProfileResponse> => {
    const response = await api.put<{ data: HealthProfileResponse }>('/api/v1/health-profile', input)
    return response.data.data
  },
}
