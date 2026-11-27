import Button from '../Button/Button'
import './WishCard.css'

function WishCard({
  wish,
  onEdit,
  onDelete,
  canBook,
  onBookItem,
  onCancelBooking,
  bookingItemId
}) {
  const formattedPrice = wish.price
    ? new Intl.NumberFormat('ru-RU', {
        style: 'currency',
        currency: wish.price.currency
      }).format(wish.price.amount_minor / 100)
    : null

  return (
    <article className="wish-card">
      {wish.image && (
        <img
          className="wish-card__image"
          src={wish.image}
          alt={wish.title}
        />
      )}

      <div className="wish-card__content">
        <h3 className="wish-card__title">{wish.title}</h3>

        {wish.description && (
          <p className="wish-card__description">
            {wish.description}
          </p>
        )}

        {formattedPrice && (
          <p className="wish-card__price">{formattedPrice}</p>
        )}

        {wish.product_link && (
          <a
            className="wish-card__product-link"
            href={wish.product_link}
            target="_blank"
            rel="noopener noreferrer"
          >
            Посмотреть товар
          </a>
        )}

        {wish.items?.length > 0 && (
          <div className="wish-card__items">
            <h4>Пункты желания</h4>

            {wish.items.map(item => (
              <div className="wish-card__item" key={item.id}>
                <span>{item.title}</span>

                {canBook && (
                  <div className="wish-card__booking">
                    {item.is_booked_by_me === true ? (
                      <Button
                        variant="accent"
                        onClick={() => onCancelBooking(wish.id, item.id)}
                        disabled={bookingItemId === item.id}
                      >
                        Отменить бронь
                      </Button>
                    ) : item.booking_status === 'free' ? (
                      <Button
                        onClick={() => onBookItem(wish.id, item.id)}
                        disabled={bookingItemId === item.id}
                      >
                        Забронировать
                      </Button>
                    ) : item.booking_status === 'booked' ? (
                      <span className="wish-card__booked">
                        Уже забронировано
                      </span>
                    ) : null}
                  </div>
                )}
              </div>
            ))}
          </div>
        )}
      </div>

      <div className="wish-card__actions">
        {onEdit && (
          <Button variant="accent" onClick={onEdit}>
            Редактировать
          </Button>
        )}

        {onDelete && (
          <Button variant="danger" onClick={onDelete}>
            Удалить
          </Button>
        )}
      </div>
    </article>
  )
}

export default WishCard