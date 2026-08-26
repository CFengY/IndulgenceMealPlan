import { useEffect, useState, type FormEvent } from 'react'
import { isAxiosError } from 'axios'
import { Activity, Dumbbell, Flame, HeartPulse, Ruler, Scale, Save, ShieldCheck } from 'lucide-react'
import {
  healthProfileService,
  type ActivityLevel,
  type DailyNutritionTarget,
  type Gender,
  type HealthProfileInput,
  type NutritionGoal,
} from '../../services/healthProfile'

const defaultProfile: HealthProfileInput = {
  gender: 'male',
  age: 25,
  height_cm: 170,
  weight_kg: 65,
  activity_level: 'moderate',
  goal: 'maintain',
}

const activityOptions: Array<{ value: ActivityLevel; label: string; description: string }> = [
  { value: 'sedentary', label: '久坐', description: '日常久坐，几乎不运动' },
  { value: 'light', label: '轻度活动', description: '每周运动 1–3 天' },
  { value: 'moderate', label: '中度活动', description: '每周运动 3–5 天' },
  { value: 'active', label: '高度活动', description: '每周高强度运动 6–7 天' },
  { value: 'very_active', label: '非常高', description: '体力劳动或高强度训练' },
]

const goalOptions: Array<{ value: NutritionGoal; label: string; description: string }> = [
  { value: 'lose', label: '减脂', description: '每日预算减少 500 kcal' },
  { value: 'maintain', label: '维持', description: '以当前消耗为预算' },
  { value: 'gain', label: '增肌', description: '每日预算增加 300 kcal' },
]

const HealthGoals = () => {
  const [profile, setProfile] = useState<HealthProfileInput>(defaultProfile)
  const [target, setTarget] = useState<DailyNutritionTarget | null>(null)
  const [loading, setLoading] = useState(true)
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState('')
  const [message, setMessage] = useState('')

  useEffect(() => {
    const loadProfile = async () => {
      try {
        const data = await healthProfileService.get()
        setProfile({
          gender: data.profile.gender,
          age: data.profile.age,
          height_cm: data.profile.height_cm,
          weight_kg: data.profile.weight_kg,
          activity_level: data.profile.activity_level,
          goal: data.profile.goal,
        })
        setTarget(data.daily_target)
      } catch (err: unknown) {
        if (!isAxiosError(err) || err.response?.status !== 404) {
          setError(isAxiosError<{ error?: string }>(err) ? err.response?.data?.error || '加载营养目标失败' : '加载营养目标失败')
        }
      } finally {
        setLoading(false)
      }
    }
    loadProfile()
  }, [])

  const updateNumber = (field: 'age' | 'height_cm' | 'weight_kg', value: string) => {
    setProfile((current) => ({ ...current, [field]: Number(value) }))
  }

  const save = async (event: FormEvent) => {
    event.preventDefault()
    setSaving(true)
    setError('')
    setMessage('')
    try {
      const data = await healthProfileService.upsert(profile)
      setTarget(data.daily_target)
      setMessage('营养目标已更新，首页预算已按新目标计算。')
    } catch (err: unknown) {
      setError(isAxiosError<{ error?: string }>(err) ? err.response?.data?.error || '保存营养目标失败' : '保存营养目标失败')
    } finally {
      setSaving(false)
    }
  }

  if (loading) {
    return <div className="flex justify-center py-12"><div className="h-10 w-10 animate-spin rounded-full border-b-2 border-blue-500" /></div>
  }

  return (
    <div>
      <div className="mb-8 flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
        <div>
          <p className="mb-1 text-sm font-semibold tracking-wide text-blue-600">YOUR DAILY BASELINE</p>
          <h1 className="text-3xl font-bold text-gray-800 dark:text-gray-100">营养目标</h1>
          <p className="mt-2 text-gray-600 dark:text-gray-400">先定下每天的基线，再决定每一餐怎么安排。</p>
        </div>
        <div className="flex items-center gap-2 text-sm text-gray-500 dark:text-gray-400"><ShieldCheck size={18} className="text-emerald-500" />基于 Mifflin–St Jeor 公式估算</div>
      </div>

      {error && <div className="mb-6 rounded-lg border border-red-200 bg-red-50 p-4 text-sm text-red-600">{error}</div>}
      {message && <div className="mb-6 rounded-lg border border-emerald-200 bg-emerald-50 p-4 text-sm text-emerald-700">{message}</div>}

      <div className="grid gap-8 lg:grid-cols-[minmax(0,1fr)_360px]">
        <form onSubmit={save} className="space-y-7">
          <section className="rounded-xl border bg-white p-6 dark:bg-gray-800">
            <div className="mb-5 flex items-center gap-3"><HeartPulse className="text-rose-500" /><div><h2 className="font-bold text-gray-800 dark:text-gray-100">身体数据</h2><p className="text-sm text-gray-500 dark:text-gray-400">用于估算基础代谢与日常消耗。</p></div></div>
            <div className="grid gap-5 sm:grid-cols-2">
              <label className="text-sm font-medium text-gray-700 dark:text-gray-200">性别
                <select value={profile.gender} onChange={(e) => setProfile((current) => ({ ...current, gender: e.target.value as Gender }))} className="mt-2 w-full rounded-lg border border-gray-300 bg-white px-3 py-2.5 dark:border-gray-600 dark:bg-gray-900">
                  <option value="male">男性</option><option value="female">女性</option>
                </select>
              </label>
              <label className="text-sm font-medium text-gray-700 dark:text-gray-200">年龄
                <input required min="18" max="100" type="number" value={profile.age} onChange={(e) => updateNumber('age', e.target.value)} className="mt-2 w-full rounded-lg border border-gray-300 bg-white px-3 py-2.5 dark:border-gray-600 dark:bg-gray-900" />
              </label>
              <label className="text-sm font-medium text-gray-700 dark:text-gray-200"><span className="inline-flex items-center gap-1"><Ruler size={15} />身高（cm）</span>
                <input required min="100" max="250" type="number" value={profile.height_cm} onChange={(e) => updateNumber('height_cm', e.target.value)} className="mt-2 w-full rounded-lg border border-gray-300 bg-white px-3 py-2.5 dark:border-gray-600 dark:bg-gray-900" />
              </label>
              <label className="text-sm font-medium text-gray-700 dark:text-gray-200"><span className="inline-flex items-center gap-1"><Scale size={15} />体重（kg）</span>
                <input required min="30" max="300" step="0.1" type="number" value={profile.weight_kg} onChange={(e) => updateNumber('weight_kg', e.target.value)} className="mt-2 w-full rounded-lg border border-gray-300 bg-white px-3 py-2.5 dark:border-gray-600 dark:bg-gray-900" />
              </label>
            </div>
          </section>

          <section className="rounded-xl border bg-white p-6 dark:bg-gray-800">
            <div className="mb-5 flex items-center gap-3"><Activity className="text-blue-500" /><div><h2 className="font-bold text-gray-800 dark:text-gray-100">日常活动</h2><p className="text-sm text-gray-500 dark:text-gray-400">选择最接近你过去一个月的状态。</p></div></div>
            <div className="grid gap-3 sm:grid-cols-2">
              {activityOptions.map((option) => <button key={option.value} type="button" onClick={() => setProfile((current) => ({ ...current, activity_level: option.value }))} className={`rounded-lg border p-3 text-left transition ${profile.activity_level === option.value ? 'border-blue-500 bg-blue-50 ring-1 ring-blue-500 dark:bg-blue-950/30' : 'border-gray-200 hover:border-blue-300 dark:border-gray-700'}`}><p className="font-medium text-gray-800 dark:text-gray-100">{option.label}</p><p className="mt-1 text-xs text-gray-500 dark:text-gray-400">{option.description}</p></button>)}
            </div>
          </section>

          <section className="rounded-xl border bg-white p-6 dark:bg-gray-800">
            <div className="mb-5 flex items-center gap-3"><Dumbbell className="text-violet-500" /><div><h2 className="font-bold text-gray-800 dark:text-gray-100">当前目标</h2><p className="text-sm text-gray-500 dark:text-gray-400">目标影响每天的热量预算。</p></div></div>
            <div className="grid gap-3 sm:grid-cols-3">
              {goalOptions.map((option) => <button key={option.value} type="button" onClick={() => setProfile((current) => ({ ...current, goal: option.value }))} className={`rounded-lg border p-4 text-left transition ${profile.goal === option.value ? 'border-violet-500 bg-violet-50 ring-1 ring-violet-500 dark:bg-violet-950/30' : 'border-gray-200 hover:border-violet-300 dark:border-gray-700'}`}><p className="font-medium text-gray-800 dark:text-gray-100">{option.label}</p><p className="mt-1 text-xs text-gray-500 dark:text-gray-400">{option.description}</p></button>)}
            </div>
          </section>
          <button disabled={saving} type="submit" className="inline-flex items-center gap-2 rounded-lg bg-gradient-to-r from-blue-500 to-violet-500 px-5 py-3 font-medium text-white transition hover:opacity-90 disabled:opacity-50"><Save size={18} />{saving ? '保存中…' : '保存并计算目标'}</button>
        </form>

        <aside className="h-fit rounded-2xl bg-gradient-to-br from-slate-900 via-slate-800 to-violet-950 p-6 text-white shadow-xl lg:sticky lg:top-6">
          <div className="mb-7 flex items-center justify-between"><div><p className="text-xs font-semibold tracking-[0.2em] text-violet-200">DAILY TARGET</p><h2 className="mt-2 text-xl font-bold">你的目标配方</h2></div><Flame className="text-orange-300" /></div>
          {target ? <><p className="text-5xl font-bold tracking-tight">{Math.round(target.calories)}<span className="ml-1 text-lg font-medium text-slate-300">kcal</span></p><p className="mt-2 text-sm text-slate-300">每日热量预算</p><div className="my-7 border-t border-white/15" /><div className="space-y-4"><TargetLine label="蛋白质" value={target.protein_g} color="bg-rose-400" /><TargetLine label="脂肪" value={target.fat_g} color="bg-amber-300" /><TargetLine label="碳水" value={target.carbs_g} color="bg-sky-300" /></div></> : <div className="rounded-xl border border-dashed border-white/30 p-5 text-sm leading-6 text-slate-300">填写并保存左侧信息后，这里会显示基于你的身体数据计算出的每日预算。</div>}
          <p className="mt-8 text-xs leading-5 text-slate-400">这是一般营养估算，不替代医疗或临床营养建议。存在疾病、孕哺或特殊需求时，请咨询专业人士。</p>
        </aside>
      </div>
    </div>
  )
}

const TargetLine = ({ label, value, color }: { label: string; value: number; color: string }) => <div><div className="mb-1 flex justify-between text-sm"><span className="text-slate-300">{label}</span><span className="font-semibold">{Math.round(value)} g</span></div><div className="h-1.5 rounded-full bg-white/15"><div className={`h-1.5 rounded-full ${color}`} style={{ width: `${Math.min(100, Math.max(10, value / 2))}%` }} /></div></div>

export default HealthGoals
