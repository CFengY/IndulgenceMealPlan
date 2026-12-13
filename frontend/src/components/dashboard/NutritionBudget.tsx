import { useEffect, useState } from 'react'
import { isAxiosError } from 'axios'
import { Link } from 'react-router-dom'
import { Beef, Droplets, Target, Wheat, ChevronRight } from 'lucide-react'
import { nutritionService, type NutritionDashboard, type NutritionProgress } from '../../services/nutrition'

const nutrients = [
  { key: 'protein_g', label: '蛋白质', icon: Beef, color: '#eb8269' },
  { key: 'fat_g', label: '脂肪', icon: Droplets, color: '#eeae38' },
  { key: 'carbs_g', label: '碳水', icon: Wheat, color: '#5a9ac2' },
] as const

function percent(consumed: number, target: number) {
  return target > 0 ? Math.max(0, Math.min(100, 100 * consumed / target)) : 0
}

function remaining(value: number) {
  return (value < 0 ? '超出 ' : '剩余 ') + Math.abs(Math.round(value))
}

function Budget({ data }: { data: NutritionProgress }) {
  const { target, consumed } = data
  return <div className="budget-body">
    <div className="calorie-summary">
      <div className="energy-ring">
        <svg viewBox="0 0 120 120" aria-hidden="true">
          <circle cx="60" cy="60" r="54" stroke="var(--line)" />
          <circle cx="60" cy="60" r="54" pathLength="100" stroke="var(--green)"
            strokeOpacity={consumed.calories > 0 ? 1 : 0}
            strokeDasharray={percent(consumed.calories, target.calories) + ' 100'} />
        </svg>
        <small>{data.remaining.calories < 0 ? '超出' : '剩余'}</small>
        <strong>{Math.abs(Math.round(data.remaining.calories))}</strong>
        <small>kcal</small>
      </div>
      <dl>
        <dt>已经摄入</dt><dd>{Math.round(consumed.calories)} kcal</dd>
        <dt>热量目标</dt><dd>{Math.round(target.calories)} kcal</dd>
      </dl>
    </div>
    <div className="nutrients">
      {nutrients.map(({ key, label, icon: Icon, color }) =>
        <div key={key}>
          <div className="nutrient-title">
            <Icon size={17} color={color} />{label}
            <span>{Math.round(consumed[key])} / {Math.round(target[key])} g</span>
          </div>
          <div className="progress-track">
            <div style={{ width: percent(consumed[key], target[key]) + '%', background: color }} />
          </div>
          <small>{remaining(data.remaining[key])} g</small>
        </div>)}
    </div>
  </div>
}

export default function NutritionBudget() {
  const [dashboard, setDashboard] = useState<NutritionDashboard | null>(null)
  const [status, setStatus] = useState<'loading' | 'unconfigured' | 'error' | 'ready'>('loading')

  useEffect(() => {
    let active = true
    nutritionService.getDashboard().then(data => {
      if (!active) return
      setDashboard(data)
      setStatus('ready')
    }).catch(err => {
      if (active) setStatus(isAxiosError(err) && err.response?.status === 404 ? 'unconfigured' : 'error')
    })
    return () => { active = false }
  }, [])

  if (status === 'loading') return <div className="journal-loading" role="status">正在读取营养目标…</div>
  if (status === 'unconfigured') return <section className="goal-invite">
    <Target size={30} />
    <div>
      <h2>设置营养目标</h2>
      <p>填好身体数据和目标，就能在这里查看今天还可以摄入多少热量。</p>
    </div>
    <Link className="journal-button" to="/goals">去设置</Link>
  </section>
  if (!dashboard) return <p role="alert">营养目标加载失败，请稍后重试。</p>

  const { today, week } = dashboard
  return <section className="budget">
    <header>
      <h2>今日营养预算</h2>
      <Link to="/goals">调整目标<ChevronRight size={16} /></Link>
    </header>
    <Budget data={today} />
    <div className="week-summary">
      <span>本周已记录</span>
      <div className="progress-track"><div style={{ width: percent(week.consumed.calories, week.target.calories) + '%' }} /></div>
      <span>{Math.round(week.consumed.calories)} / {Math.round(week.target.calories)} kcal</span>
    </div>
  </section>
}
