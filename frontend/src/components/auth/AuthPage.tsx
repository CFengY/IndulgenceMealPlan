import { useState, type FormEvent } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { isAxiosError } from 'axios'
import { ArrowRight, Eye, EyeOff, LoaderCircle, LockKeyhole, Smile, UserRound } from 'lucide-react'
import { useAuth } from '../../contexts/session'
import { Brand, ThemeSwitch } from '../common/Brand'
import { DemoNotice } from '../common/DemoNotice'
import './auth.css'

function PasswordField({ confirm = false, creating }: { confirm?: boolean; creating: boolean }) {
  const [shown, setShown] = useState(false)
  const id = confirm ? 'confirmPassword' : 'password'
  return <div>
    <label htmlFor={id}>{confirm ? '确认密码' : '密码'}</label>
    <div className="auth-input">
      <LockKeyhole size={19} />
      <input id={id} name={id} type={shown ? 'text' : 'password'}
        placeholder={confirm ? '请再次输入密码' : '请输入密码'}
        autoComplete={creating ? 'new-password' : 'current-password'} required />
      <button type="button" aria-label={shown ? '隐藏密码' : '显示密码'}
        aria-controls={id} aria-pressed={shown} onClick={() => setShown(!shown)}>
        {shown ? <EyeOff size={19} /> : <Eye size={19} />}
      </button>
    </div>
  </div>
}

export default function AuthPage({ creating = false }: { creating?: boolean }) {
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const { login, register } = useAuth()
  const navigate = useNavigate()

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (busy) return
    const form = new FormData(event.currentTarget)
    const username = String(form.get('username'))
    const password = String(form.get('password'))
    if (creating && password !== form.get('confirmPassword')) {
      setError('两次输入的密码不一致')
      return
    }
    setError('')
    setBusy(true)
    try {
      if (creating) await register(username, password, String(form.get('name') || '') || undefined)
      else await login(username, password)
      navigate('/')
    } catch (err) {
      const message = isAxiosError<{ error: string }>(err) ? err.response?.data?.error : null
      setError(message || (creating ? '注册失败，请稍后重试' : '登录失败，请检查用户名和密码'))
    } finally {
      setBusy(false)
    }
  }

  return (
    <main className={creating ? 'access-page is-register' : 'access-page'}>
      <div className="access-art">
        <Brand />
        <p>好好吃饭，<br />也吃点喜欢的。</p>
      </div>
      <ThemeSwitch />
      <div className="access-body">
        <div className="access-inner">
          <h1>{creating ? '创建账号' : '欢迎回来'}
            <svg width="35" height="34" viewBox="0 0 35 34" aria-hidden="true">
              <path d="m4 14 3-10m6 16L25 7m-4 21 10-3" fill="none" stroke="#f9b32c" strokeWidth="4.5" strokeLinecap="round" />
            </svg>
          </h1>
          <DemoNotice />
          <form onSubmit={submit}>
            {creating && <div>
              <label htmlFor="name">昵称 <span>（选填）</span></label>
              <div className="auth-input">
                <Smile size={19} />
                <input name="name" id="name" placeholder="怎么称呼你？" autoComplete="nickname" />
              </div>
            </div>}
            <div>
              <label htmlFor="username">用户名</label>
              <div className="auth-input">
                <UserRound size={19} />
                <input id="username" name="username" placeholder="请输入用户名" autoComplete="username" required />
              </div>
            </div>
            <PasswordField creating={creating} />
            {creating && <PasswordField confirm creating />}
            {error && <p className="auth-error" role="alert">{error}</p>}
            <button className="journal-button" disabled={busy}>
              {creating ? (busy ? '注册中…' : '注册') : (busy ? '登录中…' : '登录')}
              {busy ? <LoaderCircle size={19} className="animate-spin" /> : <ArrowRight size={19} />}
            </button>
          </form>
          <div className="access-switch">
            {creating ? '已有账号？' : '还没有账号？'}
            <Link to={creating ? '/login' : '/register'}>{creating ? '立即登录' : '立即注册'}</Link>
          </div>
        </div>
      </div>
    </main>
  )
}
