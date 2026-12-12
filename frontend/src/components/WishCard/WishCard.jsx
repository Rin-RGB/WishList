import { useEffect, useState } from 'react'

import Button from '../Button/Button'
import Modal from '../Modal/Modal'
import './WishCard.css'

function WishCard({
  wish,
  onEdit,
  onDelete,
  canBook,
  onBookItem,
  onCancelBooking,
  onBookAll,
  onCancelAll,
  bookingItemId,
  bookingWishId
}) {
  const [isDetailsOpen, setIsDetailsOpen] = useState(false)
  const [imageFailed, setImageFailed] = useState(false)

  useEffect(() => {
    setImageFailed(false)
  }, [wish.image])
  const items = Array.isArray(wish.items) ? wish.items : []

  const formattedPrice = wish.price
    ? new Intl.NumberFormat('ru-RU', {
        style: 'currency',
        currency: wish.price.currency
      }).format(wish.price.amount_minor / 100)
    : null

  const isFullyBooked = items.length > 0 && (
    wish.booking_status === 'booked' ||
    items.every(item => item.booking_status === 'booked')
  )

  const singleItem = items.length === 1 ? items[0] : null
  const allBookedByMe = items.length > 0 && items.every(item => item.is_booked_by_me === true)
  const canBookAll = items.length > 1 && items.every(item =>
    item.booking_status === 'free' || item.is_booked_by_me === true
  )

  return (
    <>
      <article className={`wish-card${isFullyBooked ? ' wish-card--booked' : ''}`}>
        {wish.image && !imageFailed && (
          <img
            className="wish-card__image"
            src={wish.image}
            alt={wish.title}
            loading="lazy"
            onError={() => setImageFailed(true)}
          />
        )}
        {wish.image && imageFailed && (
          <div className="wish-card__image wish-card__image--error" role="img" aria-label="Изображение недоступно">
            Изображение недоступно
          </div>
        )}

        <div className="wish-card__content">
          <h3 className="wish-card__title">{wish.title}</h3>

          {wish.description && (
            <p className="wish-card__description">{wish.description}</p>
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

          {items.length > 1 && (
            <p>{items.length} вариантов</p>
          )}
        </div>

        <div className="wish-card__actions">
          {canBook && singleItem && (
            singleItem.is_booked_by_me === true ? (
              <Button
                variant="accent"
                onClick={() => onCancelBooking(wish.id, singleItem.id)}
                disabled={bookingItemId === singleItem.id}
              >
                Отменить бронь
              </Button>
            ) : singleItem.booking_status === 'booked' ? (
              <span className="wish-card__booked">Уже забронировано</span>
            ) : (
              <Button
                onClick={() => onBookItem(wish.id, singleItem.id)}
                disabled={bookingItemId === singleItem.id}
              >
                Забронировать
              </Button>
            )
          )}

          {items.length > 1 && (
            <Button variant="accent" onClick={() => setIsDetailsOpen(true)}>
              Подробнее
            </Button>
          )}

          {onEdit && (
            <Button variant="accent" onClick={onEdit}>Редактировать</Button>
          )}

          {onDelete && (
            <Button variant="danger" onClick={onDelete}>Удалить</Button>
          )}
        </div>
      </article>

      {isDetailsOpen && (
        <Modal title={wish.title} onClose={() => setIsDetailsOpen(false)}>
          <div className="wish-card__items">
            <h4>Варианты</h4>
            {items.map(item => (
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
                      <span className="wish-card__booked">Уже забронировано</span>
                    ) : null}
                  </div>
                )}
                {!canBook && item.booking_status && (
                  <span className="wish-card__booked">
                    {item.booking_status === 'booked' ? 'Забронировано' : 'Свободно'}
                  </span>
                )}
                {!canBook && !item.booking_status && (
                  <span className="wish-card__booked">Статус скрыт в режиме сюрприза</span>
                )}
              </div>
            ))}

            {canBook && (
              <div className="wish-card__booking">
                {allBookedByMe ? (
                  <Button
                    variant="accent"
                    onClick={() => onCancelAll(wish.id)}
                    disabled={bookingWishId === wish.id}
                  >
                    Отменить все мои брони
                  </Button>
                ) : (
                  <Button
                    onClick={() => onBookAll(wish.id)}
                    disabled={!canBookAll || bookingWishId === wish.id}
                  >
                    Забронировать все
                  </Button>
                )}
              </div>
            )}
          </div>
        </Modal>
      )}
    </>
  )
}

export default WishCard
