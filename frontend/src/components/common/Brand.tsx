import { Moon, Sun } from 'lucide-react'
import { useDarkMode } from '../../hooks/useDarkMode'

export function Brand() {
  return <span className="journal-brand">
    <img src={import.meta.env.BASE_URL + 'favicon.svg'} width="44" height="44" alt="" />
    放纵餐计划
  </span>
}

export function ThemeSwitch() {
  const { isDark, toggleDark } = useDarkMode()
  const label = isDark ? '切换到浅色模式' : '切换到深色模式'
  return <button type="button" className="theme-switch" onClick={toggleDark} title={label} aria-label={label}>
    {isDark ? <Sun size={20} /> : <Moon size={20} />}
  </button>
}
