import api from './api'
import type { NutritionDashboard } from './nutrition'
export interface CompensationAdvice { needs_compensation:boolean; per_meal_reduction:{calories:number;protein_g:number;fat_g:number;carbs_g:number} }
export interface IndulgenceMeal { ID:number; food_name:string; plan_date:string; calories:number; protein_g:number; fat_g:number; carbs_g:number; note:string }
export const indulgenceMealService={ list:async()=> (await api.get<{data:IndulgenceMeal[]}>('/api/v1/indulgence-meals')).data.data, create:async(data:Omit<IndulgenceMeal,'ID'>)=>api.post('/api/v1/indulgence-meals',data), remove:async(id:number)=>api.delete(`/api/v1/indulgence-meals/${id}`), impact:async(id:number,remainingMeals=3)=>(await api.get<{data:{impact:NutritionDashboard;compensation:CompensationAdvice}}>(`/api/v1/indulgence-meals/${id}/impact`,{params:{remaining_meals:remainingMeals}})).data.data }
