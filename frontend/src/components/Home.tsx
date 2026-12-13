import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { format, subDays } from 'date-fns'
import { CalendarDays, Plus, Coffee, Utensils, Moon, ChevronRight, ChartNoAxesCombined } from 'lucide-react'
import { mealService, type Meal, type FoodStatistic } from '../services/meal'
import NutritionBudget from './dashboard/NutritionBudget'
import './dashboard/home.css'

function MealRow({ meal }: { meal: Meal }) {
  const Icon = meal.meal_type === '早餐' ? Coffee : meal.meal_type === '晚餐' ? Moon : Utensils
  return <li>
    <Link to={`/meals/edit/${meal.ID}`}>
      {meal.image_path ? <img src={mealService.getImageUrl(meal.image_path)} alt="" /> :
        <i data-kind={meal.meal_type}><Icon size={21} /></i>}
      <div>
        <strong>{meal.food_name}</strong>
        <small>{meal.meal_type}</small>
      </div>
      {meal.calories > 0 && <span>{Math.round(meal.calories)} kcal</span>}
      <ChevronRight size={17} />
    </Link>
  </li>
}

export default function Home() {
  const [meals, setMeals] = useState<Meal[]>([])
  const [foods, setFoods] = useState<FoodStatistic[]>([])
  const [status, setStatus] = useState<'loading' | 'error' | 'ready'>('loading')
  const [now] = useState(() => new Date())
  const today = format(now, 'yyyy-MM-dd')
  const start = format(subDays(now, 6), 'yyyy-MM-dd')

  useEffect(() => {
    let active = true
    mealService.getMealsByDateRange(start, today).then(result => {
      if (!active) return
      const records = (result.records || [])
        .filter(meal => meal.meal_date.slice(0, 10) === today)
        .sort((a, b) => a.created_at && b.created_at ?
          Date.parse(b.created_at) - Date.parse(a.created_at) : b.ID - a.ID)
      setMeals(records)
      setFoods((result.statistics || []).slice(0, 3))
      setStatus('ready')
    }).catch(() => { if (active) setStatus('error') })
    return () => { active = false }
  }, [start, today])

  return (
    <div className="overview">
      <header className="daily-cover">
        <Link to="/calendar"><CalendarDays size={17} />
          {now.toLocaleDateString('zh-CN', { month: 'long', day: 'numeric', weekday: 'long' })}
        </Link>
        <h1>今天吃点什么？</h1>
        <Link to="/meals/new" className="journal-button"><Plus size={19} />记一餐</Link>
      </header>
      <NutritionBudget />
      {status === 'loading' && <p role="status">正在读取用餐记录…</p>}
      {status === 'error' && <p role="alert">暂时无法读取用餐记录，请稍后重试。</p>}
      {status === 'ready' && <div className="overview-split">
        <section>
          <header>
            <h2>今日用餐</h2>
            <Link to="/meals">全部记录<ChevronRight size={16} /></Link>
          </header>
          {meals.length > 0 ?
            <ul className="today-meals">{meals.map(meal => <MealRow key={meal.ID} meal={meal} />)}</ul> :
            <div className="blank"><Utensils /><p>今天还没有记录</p>
              <Link to="/meals/new">添加第一餐</Link>
            </div>}
        </section>
        <section>
          <header>
            <h2>近 7 天常吃</h2>
            <Link to="/stats">统计分析<ChevronRight size={16} /></Link>
          </header>
          {foods.length > 0 ?
            <ol className="favorites">{foods.map(({ food_name, count }) =>
              <li key={food_name}>
                <div>{food_name}<span>{count} 次</span></div>
                <div className="progress-track"><div style={{ width: `${100 * count / (foods[0].count || 1)}%` }} /></div>
              </li>)}
            </ol> : <div className="blank"><ChartNoAxesCombined /><p>记录餐食后，这里会显示常吃的食物。</p></div>}
        </section>
      </div>}
    </div>
  )
}
