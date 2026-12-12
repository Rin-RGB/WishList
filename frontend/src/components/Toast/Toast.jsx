import { useEffect } from 'react'
import './Toast.css'

function Toast({ message, type = 'success', onClose }) {
  useEffect(() => {
    const timer = setTimeout(onClose, 3000)
    return () => clearTimeout(timer)
  }, [onClose])

  if (!message) return null

  return (
    <div className={`toast toast--${type}`} role="status">
      <span>{type === 'success' ? '✓' : '!'}</span>
      <p>{message}</p>
      <button onClick={onClose} aria-label="Закрыть">×</button>
    </div>
  )
}

export default Toast
