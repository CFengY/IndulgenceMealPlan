import api from './api'

export interface NutritionSummary {
  calories: number
  protein_g: number
  fat_g: number
  carbs_g: number
}

export interface NutritionProgress {
  consumed: NutritionSummary
  target: NutritionSummary
  remaining: NutritionSummary
}

export interface NutritionDashboard {
  date: string
  today: NutritionProgress
  week: NutritionProgress
}

export const nutritionService = {
  getDashboard: async (date?: string): Promise<NutritionDashboard> => {
    const response = await api.get<{ data: NutritionDashboard }>('/api/v1/nutrition/dashboard', {
      params: date ? { date } : undefined,
    })
    return response.data.data
  },
}
