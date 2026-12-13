import { useEffect, useState, type FormEvent } from 'react'
import { isAxiosError } from 'axios'
import { format } from 'date-fns'
import { ChartNoAxesCombined, Plus, Soup, Trash2 } from 'lucide-react'
import {
  indulgenceMealService,
  type CompensationAdvice,
  type IndulgenceMeal,
} from '../../services/indulgenceMeal'
import type { NutritionDashboard } from '../../services/nutrition'

type Impact = {
  id: number
  impact: NutritionDashboard
  compensation: CompensationAdvice
}

const nutrients = [
  ['calories', '热量 (kcal)'], ['protein_g', '蛋白质 (g)'],
  ['fat_g', '脂肪 (g)'], ['carbs_g', '碳水 (g)'],
] as const

function errorMessage(err: unknown, fallback: string) {
  return isAxiosError(err) && err.response?.data?.error || fallback
}

export default function IndulgenceMeals() {
  const [plans, setPlans] = useState<IndulgenceMeal[]>([])
  const [result, setResult] = useState<Impact | null>(null)
  const [busy, setBusy] = useState(true)
  const [error, setError] = useState('')

  function load() {
    return indulgenceMealService.list()
      .then(data => setPlans(data || []))
      .catch(err => setError(errorMessage(err, '无法读取计划，请稍后刷新。')))
      .finally(() => setBusy(false))
  }

  useEffect(() => { void load() }, [])

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const form = event.currentTarget
    const data = new FormData(form)
    setBusy(true)
    setError('')
    try {
      await indulgenceMealService.create({
        food_name: String(data.get('food_name')),
        plan_date: String(data.get('plan_date')),
        calories: Number(data.get('calories')),
        fat_g: Number(data.get('fat_g')),
        protein_g: Number(data.get('protein_g')),
        carbs_g: Number(data.get('carbs_g')),
        note: String(data.get('note')),
      })
      form.reset()
      setResult(null)
      await load()
    } catch (err) {
      setError(errorMessage(err, '保存失败，请稍后重试。'))
      setBusy(false)
    }
  }

  async function showImpact(id: number) {
    setError('')
    if (result?.id === id) return setResult(null)
    setBusy(true)
    try {
      setResult({ id, ...await indulgenceMealService.impact(id) })
    } catch (err) {
      setError(errorMessage(err, '无法计算影响，请检查营养目标是否已设置。'))
    } finally {
      setBusy(false)
    }
  }

  async function remove(plan: IndulgenceMeal) {
    if (!window.confirm(`确定删除「${plan.food_name}」的用餐计划吗？`)) return
    setError('')
    setBusy(true)
    try {
      await indulgenceMealService.remove(plan.ID)
      setResult(null)
      await load()
    } catch (err) {
      setError(errorMessage(err, '无法删除计划，请稍后重试。'))
      setBusy(false)
    }
  }

  return <div>
    <div className="mb-8">
      <h1>放纵餐计划</h1>
      <p className="text-gray-600 dark:text-gray-400">安排想吃的一餐，看看它会占用多少营养预算。</p>
    </div>
    {error && <p role="alert" className="mb-5 rounded-xl bg-red-50 p-4 text-red-700">{error}</p>}
    <div className="meal-plan">
      <form className="grid gap-5" onSubmit={submit}>
        <h2 className="text-xl font-bold">添加计划</h2>
        <label>餐食名称<input name="food_name" required placeholder="例如，周末的叉烧拉面" /></label>
        <label>计划日期<input name="plan_date" required type="date" defaultValue={format(new Date(), 'yyyy-MM-dd')} /></label>
        <div className="grid grid-cols-2 gap-4">
          {nutrients.map(([key, label]) => <label key={key}>
            {label}<input name={key} min="0" step="0.1" type="number" placeholder="0" />
          </label>)}
        </div>
        <label>备注（选填）<input name="note" placeholder="想去的餐厅、口味或份量" /></label>
        <button className="journal-button" disabled={busy}><Plus size={19} />保存计划</button>
      </form>
      <div className="space-y-4">
        {!busy && !error && !plans.length && <div className="blank"><Soup />还没有计划餐</div>}
        {plans.map(plan => <article key={plan.ID} className="plan-item">
          <time>{plan.plan_date.slice(0, 10)}</time>
          <h3>{plan.food_name}</h3>
          <p>{plan.calories} kcal</p>
          {plan.note && <p className="text-sm mt-3">{plan.note}</p>}
          <footer>
            <button disabled={busy} onClick={() => showImpact(plan.ID)} aria-expanded={result?.id === plan.ID}>
              <ChartNoAxesCombined size={17} />{result?.id === plan.ID ? '收起影响' : '查看影响'}
            </button>
            <button disabled={busy} onClick={() => remove(plan)}><Trash2 size={16} />删除</button>
          </footer>
          {result?.id === plan.ID && <section className="plan-impact">
            <p>当天剩余 {Math.round(result.impact.today.remaining.calories)} kcal</p>
            <p>本周剩余 {Math.round(result.impact.week.remaining.calories)} kcal</p>
            {result.compensation.needs_compensation &&
              <p>建议后续每餐减少约 {Math.round(result.compensation.per_meal_reduction.calories)} kcal</p>}
          </section>}
        </article>)}
      </div>
    </div>
  </div>
}
