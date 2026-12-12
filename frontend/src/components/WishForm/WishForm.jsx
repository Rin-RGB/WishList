import { useState } from 'react'

import Button from '../Button/Button'

import './WishForm.css'

function WishForm({ wish, onSubmit, onCancel, isSaving }) {
  const [title, setTitle] = useState(wish?.title || '')
  const [description, setDescription] = useState(wish?.description || '')
  const [image, setImage] = useState(wish?.image || '')
  const [imagePreviewFailed, setImagePreviewFailed] = useState(false)
  const [productLink, setProductLink] = useState(wish?.product_link || '')
  const [price, setPrice] = useState(
    wish?.price
      ? String(wish.price.amount_minor / 100)
      : ''
  )
  const [currency, setCurrency] = useState(
    wish?.price?.currency || 'RUB'
  )

  const [items, setItems] = useState(() => {
    if (!wish?.items?.length) return []

    // Единственный пункт с тем же названием, что и желание, —
    // техническая запись для бронирования основного желания, а не вариант.
    if (wish.items.length === 1 && wish.items[0].title === wish.title) {
      return []
    }

    return wish.items.map(item => ({
      id: item.id,
      title: item.title
    }))
  })

  const [error, setError] = useState('')

  function handleItemChange(index, value) {
    setItems(currentItems =>
      currentItems.map((item, itemIndex) =>
        itemIndex === index
          ? { ...item, title: value }
          : item
      )
    )
  }

  function handleAddItem() {
    if (items.length >= 20) return

    setItems(currentItems => [
      ...currentItems,
      { title: '' }
    ])
  }

  function handleRemoveItem(index) {
    if (items.length === 0) return

    setItems(currentItems =>
      currentItems.filter((_, itemIndex) => itemIndex !== index)
    )
  }

  async function handleSubmit(event) {
    event.preventDefault()
    setError('')

    const trimmedTitle = title.trim()

    const preparedItems = items.map(item => ({
      ...(item.id ? { id: item.id } : {}),
      title: item.title.trim()
    }))

    if (!trimmedTitle) {
      setError('Укажи название желания')
      return
    }

    if (preparedItems.some(item => !item.title)) {
      setError('Заполни названия всех вариантов')
      return
    }

    const numericPrice = price === '' ? null : Number(price)

    if (
      numericPrice !== null &&
      (!Number.isFinite(numericPrice) || numericPrice < 0)
    ) {
      setError('Укажи корректную цену')
      return
    }

    const wishData = {
      title: trimmedTitle,
      description: description.trim(),
      image: image.trim() || null,
      product_link: productLink.trim() || null,
      price: numericPrice === null
        ? null
        : {
            amount_minor: Math.round(numericPrice * 100),
            currency: currency.trim().toUpperCase()
          },
      // Если варианты не добавлены, создаём один технический пункт
      // с названием желания: его можно забронировать обычной кнопкой.
      items: preparedItems.length > 0
        ? preparedItems
        : [{ title: trimmedTitle }]
    }

    try {
      await onSubmit(wishData)
    } catch (error) {
      setError(error.message)
    }
  }

  return (
    <form className="wish-form" onSubmit={handleSubmit}>
      <h2>
        {wish ? 'Редактирование желания' : 'Новое желание'}
      </h2>

      <label className="wish-form__field">
        Название
        <input
          type="text"
          value={title}
          onChange={event => setTitle(event.target.value)}
          placeholder="Например, беспроводные наушники"
          maxLength={200}
          required
        />
      </label>

      <label className="wish-form__field">
        Описание
        <textarea
          value={description}
          onChange={event => setDescription(event.target.value)}
          placeholder="Расскажи подробнее о своём желании"
        />
      </label>

      <label className="wish-form__field">
        Ссылка на изображение
        <input
          type="url"
          value={image}
          onChange={event => {
            setImage(event.target.value)
            setImagePreviewFailed(false)
          }}
          placeholder="https://example.com/image.jpg"
        />
      </label>

      {image.trim() && (
        <div className="wish-form__image-preview">
          {imagePreviewFailed ? (
            <p role="status">Не удалось загрузить изображение. Проверь ссылку.</p>
          ) : (
            <img
              src={image.trim()}
              alt="Предпросмотр изображения желания"
              onError={() => setImagePreviewFailed(true)}
            />
          )}
        </div>
      )}

      <label className="wish-form__field">
        Ссылка на товар
        <input
          type="url"
          value={productLink}
          onChange={event => setProductLink(event.target.value)}
          placeholder="https://example.com/product"
        />
      </label>

      <div className="wish-form__price">
        <label className="wish-form__field">
          Цена
          <input
            type="number"
            min="0"
            step="0.01"
            value={price}
            onChange={event => setPrice(event.target.value)}
            placeholder="Например, 1500"
          />
        </label>

        <label className="wish-form__field">
          Валюта
          <select
            value={currency}
            onChange={event => setCurrency(event.target.value)}
          >
            <option value="RUB">RUB</option>
            <option value="EUR">EUR</option>
            <option value="USD">USD</option>
          </select>
        </label>
      </div>

      <div className="wish-form__items">
        <h3>Варианты (необязательно)</h3>

        <p>
          Добавь варианты, если есть из чего выбирать. Если вариантов нет, будет использоваться основное название желания.
        </p>

        {items.map((item, index) => (
          <div className="wish-form__item" key={item.id || index}>
            <input
              type="text"
              value={item.title}
              onChange={event =>
                handleItemChange(index, event.target.value)
              }
              placeholder={`Вариант ${index + 1}`}
            />

            <Button
              variant="danger"
              onClick={() => handleRemoveItem(index)}
              disabled={items.length === 0}
            >
              Удалить
            </Button>
          </div>
        ))}

        <Button
          variant="accent"
          onClick={handleAddItem}
          disabled={items.length >= 20}
        >
          Добавить вариант
        </Button>
      </div>

      {error && (
        <p className="wish-form__error" role="alert">
          {error}
        </p>
      )}

      <div className="wish-form__actions">
        <Button type="submit" disabled={isSaving}>
          {isSaving ? 'Сохраняем...' : 'Сохранить'}
        </Button>

        <Button
          variant="accent"
          onClick={onCancel}
          disabled={isSaving}
        >
          Отмена
        </Button>
      </div>
    </form>
  )
}

export default WishForm
