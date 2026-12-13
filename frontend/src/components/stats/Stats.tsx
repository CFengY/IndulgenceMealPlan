import React, { useState, useEffect } from 'react'
import { format, subDays } from 'date-fns'
import { mealService } from '../../services/meal'
import type { DateRangeResult } from '../../services/meal'
import { BarChart3, Calendar as CalendarIcon, TrendingUp, PieChart, Download, Flame, Beef, Droplets, Wheat } from 'lucide-react'

const Stats: React.FC = () => {
  const [startDate, setStartDate] = useState(() => format(subDays(new Date(), 29), 'yyyy-MM-dd'))
  const [endDate, setEndDate] = useState(() => format(new Date(), 'yyyy-MM-dd'))
  const [result, setResult] = useState<DateRangeResult | null>(null)
  const [loading, setLoading] = useState(true)
  const [failure, setFailure] = useState('')
  const [revision, setRevision] = useState(0)
  const valid = startDate && endDate && startDate <= endDate
  const error = valid ? failure : '请选择有效的起止日期。'

  function fetchStats() {
    setRevision(value => value + 1)
    setLoading(true)
    setFailure('')
  }

  useEffect(() => {
    if (!valid) return
    let active = true
    mealService.getMealsByDateRange(startDate, endDate).then(data => {
      if (active) setResult({ ...data, records: data.records || [], statistics: data.statistics || [] })
    }).catch(() => {
      if (active) {
        setFailure('获取统计数据失败，请重试。')
        setResult(null)
      }
    }).finally(() => { if (active) setLoading(false) })
    return () => { active = false }
  }, [startDate, endDate, revision, valid])

  const getMealTypeCount = () => {
    if (!result) return { 早餐: 0, 午餐: 0, 晚餐: 0 }

    const counts = { 早餐: 0, 午餐: 0, 晚餐: 0 }
    result.records.forEach((record) => {
      if (record.meal_type in counts) {
        counts[record.meal_type as keyof typeof counts]++
      }
    })
    return counts
  }

  const mealTypeCounts = getMealTypeCount()
  const totalMeals = result ? result.records.length : 0
  const topFoods = result ? result.statistics.slice(0, 5) : []

  return (
    <div>
      <div className="mb-8">
        <h1 className="text-2xl font-bold text-gray-800 dark:text-gray-100">统计分析</h1>
        <p className="text-gray-600 dark:text-gray-400">按日期查看餐食分布、营养摄入和常吃的食物。</p>
      </div>

      {/* 日期选择器 */}
      <div className="bg-white dark:bg-gray-800 border rounded-xl p-6 mb-8">
        <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-[1fr_1fr_auto] xl:items-end">
          <div className="flex-1">
            <label htmlFor="startDate" className="block text-sm font-medium text-gray-700 dark:text-gray-200 mb-2">开始日期</label>
            <input
              type="date"
              id="startDate" value={startDate}
              onChange={(e) => { setStartDate(e.target.value); fetchStats() }}
              className="w-full px-4 py-3 border border-gray-300 dark:border-gray-600 rounded-lg focus:ring-2 focus:ring-brand-500 focus:border-brand-500 transition"
            />
          </div>
          <div className="flex-1">
            <label htmlFor="endDate" className="block text-sm font-medium text-gray-700 dark:text-gray-200 mb-2">结束日期</label>
            <input
              type="date"
              id="endDate" value={endDate}
              onChange={(e) => { setEndDate(e.target.value); fetchStats() }}
              className="w-full px-4 py-3 border border-gray-300 dark:border-gray-600 rounded-lg focus:ring-2 focus:ring-brand-500 focus:border-brand-500 transition"
            />
          </div>
          <div className="flex flex-wrap items-end gap-2 sm:col-span-2 xl:col-span-1">
            <button
              onClick={fetchStats}
              disabled={loading || !valid}
              className="bg-brand-600 text-white px-4 py-3 rounded-lg font-medium hover:opacity-90 transition disabled:opacity-50"
            >
              {loading && valid ? '查询中...' : '更新查询'}
            </button>
            {valid && !loading && result && result.records.length > 0 && (
              <button
                onClick={() => mealService.exportCSV(startDate, endDate).catch(() => setFailure('导出失败，请稍后重试。'))}
                className="flex items-center space-x-2 px-4 py-3 border border-gray-300 dark:border-gray-600 text-gray-700 dark:text-gray-200 rounded-lg hover:bg-gray-50 dark:hover:bg-gray-700 dark:bg-gray-900 transition"
              >
                <Download size={18} />
                <span>导出 CSV</span>
              </button>
            )}
          </div>
        </div>
      </div>

      {error && (
        <div className="mb-6 p-4 bg-red-50 border border-red-200 rounded-lg text-red-600">
          {error}
        </div>
      )}

      {!valid ? null : loading ? (
        <div className="flex justify-center py-12">
          <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-brand-500"></div>
        </div>
      ) : result ? (
        <>
          {/* 概览卡片 */}
          <div className="grid grid-cols-2 md:grid-cols-4 gap-3 sm:gap-5 mb-8">
            <div className="bg-brand-600 text-white rounded-xl p-6 stat-pill">
              <div className="flex items-center">
                <BarChart3 className="h-8 w-8 mr-3" />
                <div>
                  <p className="text-sm opacity-90">总记录数</p>
                  <p className="text-3xl font-bold">{totalMeals}</p>
                </div>
              </div>
            </div>

            <div className="bg-white dark:bg-gray-800 border rounded-xl p-6 stat-pill">
              <div className="flex items-center">
                <CalendarIcon className="h-8 w-8 mr-3 text-brand-500" />
                <div>
                  <p className="text-sm text-gray-600 dark:text-gray-400">早餐次数</p>
                  <p className="text-3xl font-bold text-gray-800 dark:text-gray-100">{mealTypeCounts.早餐}</p>
                </div>
              </div>
            </div>

            <div className="bg-white dark:bg-gray-800 border rounded-xl p-6 stat-pill">
              <div className="flex items-center">
                <CalendarIcon className="h-8 w-8 mr-3 text-green-500" />
                <div>
                  <p className="text-sm text-gray-600 dark:text-gray-400">午餐次数</p>
                  <p className="text-3xl font-bold text-gray-800 dark:text-gray-100">{mealTypeCounts.午餐}</p>
                </div>
              </div>
            </div>

            <div className="bg-white dark:bg-gray-800 border rounded-xl p-6 stat-pill">
              <div className="flex items-center">
                <CalendarIcon className="h-8 w-8 mr-3 text-purple-500" />
                <div>
                  <p className="text-sm text-gray-600 dark:text-gray-400">晚餐次数</p>
                  <p className="text-3xl font-bold text-gray-800 dark:text-gray-100">{mealTypeCounts.晚餐}</p>
                </div>
              </div>
            </div>
          </div>

          {/* 营养汇总卡片 */}
          {result.nutrition_summary && (
            <div className="grid grid-cols-2 md:grid-cols-4 gap-3 sm:gap-5 mb-8">
              <div className="bg-white dark:bg-gray-800 border rounded-xl p-4">
                <div className="flex items-center mb-2">
                  <Flame className="h-5 w-5 text-orange-500 mr-2" />
                  <span className="text-sm text-gray-600 dark:text-gray-400">总热量</span>
                </div>
                <p className="text-2xl font-bold text-gray-800 dark:text-gray-100">
                  {Math.round(result.nutrition_summary.calories)}
                  <span className="text-sm font-normal text-gray-500 dark:text-gray-400 ml-1">kcal</span>
                </p>
              </div>
              <div className="bg-white dark:bg-gray-800 border rounded-xl p-4">
                <div className="flex items-center mb-2">
                  <Beef className="h-5 w-5 text-red-500 mr-2" />
                  <span className="text-sm text-gray-600 dark:text-gray-400">总蛋白质</span>
                </div>
                <p className="text-2xl font-bold text-gray-800 dark:text-gray-100">
                  {Math.round(result.nutrition_summary.protein_g)}
                  <span className="text-sm font-normal text-gray-500 dark:text-gray-400 ml-1">g</span>
                </p>
              </div>
              <div className="bg-white dark:bg-gray-800 border rounded-xl p-4">
                <div className="flex items-center mb-2">
                  <Droplets className="h-5 w-5 text-yellow-500 mr-2" />
                  <span className="text-sm text-gray-600 dark:text-gray-400">总脂肪</span>
                </div>
                <p className="text-2xl font-bold text-gray-800 dark:text-gray-100">
                  {Math.round(result.nutrition_summary.fat_g)}
                  <span className="text-sm font-normal text-gray-500 dark:text-gray-400 ml-1">g</span>
                </p>
              </div>
              <div className="bg-white dark:bg-gray-800 border rounded-xl p-4">
                <div className="flex items-center mb-2">
                  <Wheat className="h-5 w-5 text-amber-600 mr-2" />
                  <span className="text-sm text-gray-600 dark:text-gray-400">总碳水</span>
                </div>
                <p className="text-2xl font-bold text-gray-800 dark:text-gray-100">
                  {Math.round(result.nutrition_summary.carbs_g)}
                  <span className="text-sm font-normal text-gray-500 dark:text-gray-400 ml-1">g</span>
                </p>
              </div>
            </div>
          )}

          <div className="grid grid-cols-1 lg:grid-cols-2 gap-8">
            {/* 热门食物排行 */}
            <div className="bg-white dark:bg-gray-800 border rounded-xl p-6">
              <div className="flex items-center mb-6">
                <TrendingUp className="h-6 w-6 mr-2 text-brand-500" />
                <h2 className="text-xl font-bold text-gray-800 dark:text-gray-100">热门食物排行</h2>
              </div>
              <div className="space-y-4">
                {!topFoods.length && <p className="text-sm text-gray-500 dark:text-gray-400">这段时间还没有用餐记录。</p>}
                {topFoods.map((food, index) => (
                  <div key={food.food_name} className="flex items-center">
                    <div className={`w-8 h-8 flex items-center justify-center rounded-lg mr-3 ${
                      index === 0 ? 'bg-yellow-100 text-yellow-800' :
                      index === 1 ? 'bg-gray-100 dark:bg-gray-700 text-gray-800 dark:text-gray-100' :
                      index === 2 ? 'bg-orange-100 text-orange-800' :
                      'bg-gray-100 dark:bg-gray-700 text-gray-600'
                    }`}>
                      <span className="font-bold">{index + 1}</span>
                    </div>
                    <div className="flex-1">
                      <h4 className="font-medium text-gray-800 dark:text-gray-100">{food.food_name}</h4>
                      <div className="w-full bg-gray-200 rounded-full h-2 mt-1">
                        <div
                          className="bg-brand-600 h-2 rounded-full"
                          style={{ width: `${(food.count / (topFoods[0]?.count || 1)) * 100}%` }}
                        ></div>
                      </div>
                    </div>
                    <div className="ml-4 text-right">
                      <p className="text-2xl font-bold text-gray-800 dark:text-gray-100">{food.count}</p>
                      <p className="text-sm text-gray-500 dark:text-gray-400">次</p>
                    </div>
                  </div>
                ))}
              </div>
            </div>

            {/* 餐类分布 */}
            <div className="bg-white dark:bg-gray-800 border rounded-xl p-6">
              <div className="flex items-center mb-6">
                <PieChart className="h-6 w-6 mr-2 text-green-500" />
                <h2 className="text-xl font-bold text-gray-800 dark:text-gray-100">餐类分布</h2>
              </div>
              <div className="space-y-4">
                {Object.entries(mealTypeCounts).map(([type, count]) => (
                  <div key={type} className="flex items-center">
                    <div className={`w-12 h-12 rounded-full flex items-center justify-center mr-4 ${
                      type === '早餐' ? 'bg-yellow-100' :
                      type === '午餐' ? 'bg-brand-100' :
                      'bg-purple-100'
                    }`}>
                      <span className={`font-bold ${
                        type === '早餐' ? 'text-yellow-600' :
                        type === '午餐' ? 'text-brand-600' :
                        'text-purple-600'
                      }`}>
                        {type === '早餐' ? '早' : type === '午餐' ? '午' : '晚'}
                      </span>
                    </div>
                    <div className="flex-1">
                      <h4 className="font-medium text-gray-800 dark:text-gray-100">{type}</h4>
                      <div className="w-full bg-gray-200 rounded-full h-2 mt-1">
                        <div
                          className={`h-2 rounded-full ${
                            type === '早餐' ? 'bg-yellow-500' :
                            type === '午餐' ? 'bg-brand-500' :
                            'bg-purple-500'
                          }`}
                          style={{ width: totalMeals > 0 ? `${(count / totalMeals) * 100}%` : '0%' }}
                        ></div>
                      </div>
                    </div>
                    <div className="ml-4 text-right">
                      <p className="text-2xl font-bold text-gray-800 dark:text-gray-100">{count}</p>
                      <p className="text-sm text-gray-500 dark:text-gray-400">
                        {totalMeals > 0 ? `${Math.round((count / totalMeals) * 100)}%` : '0%'}
                      </p>
                    </div>
                  </div>
                ))}
              </div>
            </div>
          </div>

          {/* 记录列表 */}
          {result.records.length > 0 && (
            <div className="mt-8">
              <h2 className="text-xl font-bold text-gray-800 dark:text-gray-100 mb-4">详细记录</h2>
              <div className="bg-white dark:bg-gray-800 border rounded-xl overflow-hidden">
                <div className="overflow-x-auto">
                  <table className="w-full">
                    <thead className="bg-gray-50 dark:bg-gray-900">
                      <tr>
                        <th className="py-3 px-6 text-left text-sm font-medium text-gray-700 dark:text-gray-200">日期</th>
                        <th className="py-3 px-6 text-left text-sm font-medium text-gray-700 dark:text-gray-200">食物名称</th>
                        <th className="py-3 px-6 text-left text-sm font-medium text-gray-700 dark:text-gray-200">餐类</th>
                        <th className="py-3 px-6 text-left text-sm font-medium text-gray-700 dark:text-gray-200">图片</th>
                      </tr>
                    </thead>
                    <tbody className="divide-y divide-gray-200">
                      {result.records.map((record) => (
                        <tr key={record.ID} className="hover:bg-gray-50 dark:hover:bg-gray-700">
                          <td className="py-4 px-6 text-gray-800 dark:text-gray-100">{record.meal_date.slice(0, 10)}</td>
                          <td className="py-4 px-6 font-medium text-gray-800 dark:text-gray-100">{record.food_name}</td>
                          <td className="py-4 px-6">
                            <span className={`px-3 py-1 rounded-full text-sm font-medium ${
                              record.meal_type === '早餐' ? 'bg-yellow-100 text-yellow-800' :
                              record.meal_type === '午餐' ? 'bg-brand-100 text-brand-800' :
                              'bg-purple-100 text-purple-800'
                            }`}>
                              {record.meal_type}
                            </span>
                          </td>
                          <td className="py-4 px-6">
                            {record.image_path && (
                              <img
                                src={mealService.getImageUrl(record.image_path)}
                                alt={record.food_name}
                                className="w-16 h-16 object-cover rounded-lg"
                              />
                            )}
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              </div>
            </div>
          )}
        </>
      ) : null}
    </div>
  )
}

export default Stats
