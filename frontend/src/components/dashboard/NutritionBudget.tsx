import { useEffect, useState } from 'react'
import { isAxiosError } from 'axios'
import { Link } from 'react-router-dom'
import { Beef, Droplets, Flame, Target, Wheat } from 'lucide-react'
import { nutritionService, type NutritionDashboard, type NutritionSummary } from '../../services/nutrition'

const nutrientCards: Array<{ key: keyof NutritionSummary; label: string; unit: string; icon: typeof Flame; color: string; track: string }> = [
  { key: 'calories', label: '热量', unit: 'kcal', icon: Flame, color: 'text-orange-500', track: 'bg-orange-500' },
  { key: 'protein_g', label: '蛋白质', unit: 'g', icon: Beef, color: 'text-rose-500', track: 'bg-rose-500' },
  { key: 'fat_g', label: '脂肪', unit: 'g', icon: Droplets, color: 'text-yellow-500', track: 'bg-yellow-500' },
  { key: 'carbs_g', label: '碳水', unit: 'g', icon: Wheat, color: 'text-amber-600', track: 'bg-amber-500' },
]

const NutritionBudget = () => {
  const [dashboard, setDashboard] = useState<NutritionDashboard | null>(null)
  const [loading, setLoading] = useState(true)
  const [hasProfile, setHasProfile] = useState(true)

  useEffect(() => {
    const loadDashboard = async () => {
      try {
        setDashboard(await nutritionService.getDashboard())
      } catch (err: unknown) {
        if (isAxiosError(err) && err.response?.status === 404) setHasProfile(false)
      } finally {
        setLoading(false)
      }
    }
    loadDashboard()
  }, [])

  if (loading) return <div className="mb-8 h-40 animate-pulse rounded-xl bg-gray-100 dark:bg-gray-700" />

  if (!hasProfile) {
    return <section className="mb-8 rounded-xl border border-dashed border-blue-300 bg-blue-50/60 p-6 dark:border-blue-900 dark:bg-blue-950/20"><div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between"><div><div className="mb-2 flex items-center gap-2 font-bold text-gray-800 dark:text-gray-100"><Target className="text-blue-500" size={20} />还没有每日营养预算</div><p className="text-sm text-gray-600 dark:text-gray-400">用一分钟设置身体数据和目标，首页就能显示每餐后的剩余额度。</p></div><Link to="/goals" className="shrink-0 rounded-lg bg-blue-600 px-4 py-2.5 text-center text-sm font-medium text-white hover:bg-blue-700">设置营养目标</Link></div></section>
  }

  if (!dashboard) return null

  const weekPercent = dashboard.week.target.calories === 0 ? 0 : Math.min(100, Math.round((dashboard.week.consumed.calories / dashboard.week.target.calories) * 100))

  return <section className="mb-8 rounded-xl border bg-white p-6 dark:bg-gray-800"><div className="mb-6 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between"><div><p className="text-xs font-semibold tracking-[0.16em] text-blue-600">TODAY'S BUDGET</p><h2 className="mt-1 text-xl font-bold text-gray-800 dark:text-gray-100">今日营养预算</h2></div><Link to="/goals" className="text-sm font-medium text-blue-600 hover:text-blue-800">调整目标 →</Link></div><div className="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4">{nutrientCards.map(({ key, label, unit, icon: Icon, color, track }) => { const consumed = dashboard.today.consumed[key]; const target = dashboard.today.target[key]; const remaining = dashboard.today.remaining[key]; const percent = target === 0 ? 0 : Math.min(100, (consumed / target) * 100); return <article key={key} className="rounded-lg bg-gray-50 p-4 dark:bg-gray-900"><div className="mb-3 flex items-center justify-between"><span className="text-sm font-medium text-gray-600 dark:text-gray-400">{label}</span><Icon size={18} className={color} /></div><p className="text-2xl font-bold text-gray-800 dark:text-gray-100">{Math.round(remaining)}<span className="ml-1 text-xs font-medium text-gray-500">{unit} 剩余</span></p><div className="mt-3 h-2 overflow-hidden rounded-full bg-gray-200 dark:bg-gray-700"><div className={`h-full rounded-full ${track}`} style={{ width: `${percent}%` }} /></div><p className="mt-2 text-xs text-gray-500 dark:text-gray-400">已摄入 {Math.round(consumed)} / 目标 {Math.round(target)} {unit}</p></article> })}</div><div className="mt-6 rounded-lg bg-slate-50 p-4 dark:bg-slate-900"><div className="mb-2 flex items-center justify-between text-sm"><span className="font-medium text-gray-700 dark:text-gray-200">本周热量记录</span><span className="text-gray-500 dark:text-gray-400">{Math.round(dashboard.week.consumed.calories)} / {Math.round(dashboard.week.target.calories)} kcal</span></div><div className="h-2 rounded-full bg-slate-200 dark:bg-slate-700"><div className="h-2 rounded-full bg-gradient-to-r from-blue-500 to-violet-500" style={{ width: `${weekPercent}%` }} /></div><p className="mt-2 text-xs text-gray-500 dark:text-gray-400">这是周一至周日的已记录摄入，不把未记录的餐食当作已达标。</p></div></section>
}

export default NutritionBudget
