import api from './api'
import type { NutritionDashboard } from './nutrition'
export interface IndulgenceMeal { ID:number; food_name:string; plan_date:string; calories:number; protein_g:number; fat_g:number; carbs_g:number; note:string }
export const indulgenceMealService={ list:async()=> (await api.get<{data:IndulgenceMeal[]}>('/api/v1/indulgence-meals')).data.data, create:async(data:Omit<IndulgenceMeal,'ID'>)=>api.post('/api/v1/indulgence-meals',data), remove:async(id:number)=>api.delete(`/api/v1/indulgence-meals/${id}`), impact:async(id:number)=>(await api.get<{data:NutritionDashboard}>(`/api/v1/indulgence-meals/${id}/impact`)).data.data }
