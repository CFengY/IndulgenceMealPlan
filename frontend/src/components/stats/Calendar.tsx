import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { addMonths, endOfMonth, format, startOfMonth } from 'date-fns'
import { ChevronLeft, ChevronRight } from 'lucide-react'
import { mealService, type Meal } from '../../services/meal'
import './calendar.css'

const weekdays = ['日', '一', '二', '三', '四', '五', '六']

export default function Calendar() {
  const [selected, setSelected] = useState(() => new Date())
  const [meals, setMeals] = useState<Meal[]>([])
  const [status, setStatus] = useState<'loading' | 'ready' | 'error'>('loading')
  const first = startOfMonth(selected)
  const last = endOfMonth(selected)
  const startDate = format(first, 'yyyy-MM-dd')
  const endDate = format(last, 'yyyy-MM-dd')
  const today = format(new Date(), 'yyyy-MM-dd')
  const selectedDate = format(selected, 'yyyy-MM-dd')

  useEffect(() => {
    let active = true
    mealService.getMealsByDateRange(startDate, endDate).then(data => {
      if (active) {
        setMeals(data.records || [])
        setStatus('ready')
      }
    }).catch(() => {
      if (active) setStatus('error')
    })
    return () => { active = false }
  }, [startDate, endDate])

  function pick(date: Date) {
    if (date.getMonth() !== selected.getMonth() || date.getFullYear() !== selected.getFullYear()) {
      setMeals([])
      setStatus('loading')
    }
    setSelected(date)
  }

  const byDay = new Map<string, Meal[]>()
  const counts = new Map<string, number>()
  for (const meal of meals) {
    const key = meal.meal_date.slice(0, 10)
    if (!byDay.has(key)) byDay.set(key, [])
    byDay.get(key)?.push(meal)
    counts.set(meal.food_name, (counts.get(meal.food_name) || 0) + 1)
  }
  const common = Array.from(counts).sort((a, b) => b[1] - a[1])[0]?.[0]
  const dayMeals = byDay.get(selectedDate) || []

  return <div>
    <div className="mb-8">
      <h1>用餐日历</h1>
      <p className="text-gray-600 dark:text-gray-400">选择日期查看当天的全部餐食。</p>
    </div>
    <div className="calendar-panel">
      <header>
        <h2>{format(selected, 'yyyy 年 M 月')}</h2>
        <button aria-label="上个月" onClick={() => pick(addMonths(selected, -1))}><ChevronLeft size={20} /></button>
        <button onClick={() => pick(new Date())}>今天</button>
        <button aria-label="下个月" onClick={() => pick(addMonths(selected, 1))}><ChevronRight size={20} /></button>
      </header>
      {status === 'loading' && <p role="status">正在读取记录…</p>}
      {status === 'error' && <p role="alert">暂时无法读取记录，请稍后重试。</p>}
      {status === 'ready' && <>
        <div className="calendar-grid">
          {weekdays.map(label => <span key={label}>{label}</span>)}
          {Array.from({ length: last.getDate() }, (_, index) => {
            const date = new Date(first.getFullYear(), first.getMonth(), index + 1)
            const stamp = format(date, 'yyyy-MM-dd')
            const records = byDay.get(stamp) || []
            return <button key={stamp} onClick={() => pick(date)}
              aria-label={`${stamp}，${records.length} 条记录`}
              aria-current={stamp === today ? 'date' : undefined}
              aria-pressed={selectedDate === stamp}
              style={index === 0 ? { gridColumnStart: first.getDay() + 1 } : undefined}>
              <span>{index + 1}</span>
              {records.length > 0 && <small>{records.length} 餐</small>}
              {records.slice(0, 3).map(meal =>
                <span className="dish" key={meal.ID} data-kind={meal.meal_type} title={meal.food_name}>{meal.food_name}</span>
              )}
            </button>
          })}
        </div>
        <section aria-live="polite">
          <h3>{format(selected, 'M 月 d 日')}</h3>
          {!dayMeals.length && <p>这一天还没有记录。</p>}
          {dayMeals.map(meal => <Link to={`/meals/edit/${meal.ID}`} key={meal.ID}>
            <span>{meal.meal_type}</span><strong>{meal.food_name}</strong>
            {meal.calories > 0 && <span>{meal.calories} kcal</span>}
          </Link>)}
        </section>
        <footer>
          <span>本月共 <b>{meals.length}</b> 条记录</span>
          <span>早餐 <b>{meals.filter(m => m.meal_type === '早餐').length}</b> 次</span>
          <span>最常吃 <b>{common || '暂无'}</b></span>
        </footer>
      </>}
    </div>
  </div>
}
