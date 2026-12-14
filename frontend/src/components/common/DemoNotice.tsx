import { ClockAlert } from 'lucide-react'
import { demoSchedule } from '../../utils/demoReset'
import './demo-notice.css'

export function DemoNotice({ signedIn = false }: { signedIn?: boolean }) {
  return (
    <div className="meal-demo" role="note">
      <ClockAlert size={18} aria-hidden="true" />
      <div>
        <strong>仅供演示</strong>
        <span>{demoSchedule}</span>
        <p>清空账号、记录和图片。{signedIn ? '请勿上传敏感信息。' : '请勿复用密码或上传敏感信息。'}</p>
      </div>
    </div>
  )
}
