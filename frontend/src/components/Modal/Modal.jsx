import './Modal.css'

function Modal({ title, children, onClose, type = 'default', className = '' }) {
  return (
    <div className="modal-overlay" onMouseDown={onClose}>
      <div
        className={`modal ${className}`}
        onMouseDown={e => e.stopPropagation()}
        role="dialog"
        aria-modal="true"
        aria-labelledby="modal-title"
      >
        <button className="modal__close" onClick={onClose}>
          ×
        </button>

        <h2 id="modal-title">{title}</h2>

        <div className={`modal__content modal__content--${type}`}>
          {children}
        </div>
      </div>
    </div>
  )
}

export default Modal
