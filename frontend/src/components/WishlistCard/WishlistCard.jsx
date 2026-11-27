import { Link } from 'react-router-dom'

import Button from '../Button/Button'
import './WishlistCard.css'

function WishlistCard({ id, title, description, onEdit, onDelete }) {
  return (
    <article className="wishlist-card">
      <Link
        to={`/wishlist/${id}`}
        className="wishlist-card__link"
      >
        <div className="wishlist-card__content">
          <h2 className="wishlist-card__title">
            {title}
          </h2>

          <p className="wishlist-card__description">
            {description || 'Описание отсутствует'}
          </p>
        </div>
      </Link>

      <div className="wishlist-card__actions">
        <Button
          variant="accent"
          onClick={onEdit}
        >
          Редактировать
        </Button>

        <Button
          variant="danger"
          onClick={onDelete}
        >
          Удалить
        </Button>
      </div>
    </article>
  )
}

export default WishlistCard
