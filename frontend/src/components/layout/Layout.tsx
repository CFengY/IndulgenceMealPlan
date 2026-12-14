import { useEffect, useRef } from 'react'
import { Outlet, Link, NavLink, useNavigate, useLocation } from 'react-router-dom'
import {
  House, BookOpen, ChartNoAxesCombined, CalendarDays, CirclePlus, LogOut,
  Menu, X, MessageSquare, Target, Soup, UserRound,
} from 'lucide-react'
import { useAuth } from '../../contexts/session'
import ChatBot from '../chat/ChatBot'
import { Brand, ThemeSwitch } from '../common/Brand'
import { DemoNotice } from '../common/DemoNotice'
import './layout.css'

const navigation = [
  { path: '/', label: '今日概览', icon: House },
  { path: '/meals', label: '用餐记录', icon: BookOpen },
  { path: '/meals/new', label: '添加记录', icon: CirclePlus },
  { path: '/calendar', label: '用餐日历', icon: CalendarDays },
  { path: '/stats', label: '统计分析', icon: ChartNoAxesCombined },
  { path: '/goals', label: '营养目标', icon: Target },
  { path: '/indulgence-meals', label: '放纵餐计划', icon: Soup },
  { path: '/posts', label: '美食动态', icon: MessageSquare },
]

function Navigation({ close }: { close?: () => void }) {
  const { user, logout } = useAuth()
  const navigate = useNavigate()
  const { pathname } = useLocation()
  const displayName = user?.name || user?.username || '我的账号'

  async function signOut() {
    await logout()
    close?.()
    navigate('/login')
  }

  return <>
    <header>
      <Link to="/" onClick={close}><Brand /></Link>
      {close && <button className="round-button" type="button" aria-label="关闭菜单" onClick={close}><X size={19} /></button>}
    </header>
    <nav aria-label="功能导航">
      {navigation.map(({ path, label, icon: Icon }) =>
        <NavLink key={path} to={path} end onClick={close}
          className={({ isActive }) => isActive || (path === '/meals' && pathname.startsWith('/meals/edit/')) ? 'current' : ''}>
          <Icon size={20} />{label}
        </NavLink>
      )}
    </nav>
    <footer>
      <div className="account-row">
        <i>{user?.username ? displayName[0].toUpperCase() : <UserRound size={18} />}</i>
        <span className="truncate" title={displayName}>{displayName}</span>
        {!close && <ThemeSwitch />}
      </div>
      <button type="button" onClick={signOut}><LogOut size={18} />退出登录</button>
    </footer>
  </>
}

export default function Layout() {
  const dialog = useRef<HTMLDialogElement>(null)
  const { pathname } = useLocation()

  useEffect(() => {
    dialog.current?.close()
    window.scrollTo(0, 0)
  }, [pathname])

  return <div className="journal">
    <aside className="side-panel"><Navigation /></aside>
    <header className="mobile-header">
      <Link to="/"><Brand /></Link>
      <ChatBot />
      <ThemeSwitch />
      <button type="button" className="round-button" aria-label="打开菜单" aria-haspopup="dialog"
        onClick={() => dialog.current?.showModal()}><Menu size={21} /></button>
    </header>
    <dialog aria-label="菜单" ref={dialog} className="nav-drawer" onClick={e => {
      if (e.target === e.currentTarget) dialog.current?.close()
    }}>
      <div className="side-panel">
        <Navigation close={() => dialog.current?.close()} />
      </div>
    </dialog>
    <main className="journal-main">
      <DemoNotice signedIn />
      <Outlet />
    </main>
  </div>
}
