import { useEffect, useMemo, useState } from 'react'
import { useAuth } from '../../context/AuthContext'
import {
  getAdCategories,
  getAdProducts,
  createAdProduct,
  updateAdProduct,
  deleteAdProduct,
  addAdProductToWishlist,
  createAdCategory
} from '../../api/ads'
import { getWishlists } from '../../api/wishlists'
import Button from '../../components/Button/Button'
import Modal from '../../components/Modal/Modal'
import './GiftIdeas.css'


const emptyForm = {
  title: '', description: '', image: '', referral_link: '',
  price: '', currency: 'EUR', categories: []
}

function GiftIdeas() {
  const { user } = useAuth()
  const isAdmin = user?.role === 'admin'
  const [products, setProducts] = useState([])
  const [categories, setCategories] = useState([])
  const [wishlists, setWishlists] = useState([])
  const [selectedCategory, setSelectedCategory] = useState('')
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const [wishlistProduct, setWishlistProduct] = useState(null)
  const [wishlistId, setWishlistId] = useState('')
  const [editingProduct, setEditingProduct] = useState(null)
  const [isProductModalOpen, setIsProductModalOpen] = useState(false)
  const [form, setForm] = useState(emptyForm)
  const [saving, setSaving] = useState(false)
  const [newCategoryTitle, setNewCategoryTitle] = useState('')

  async function loadCatalog() {
    setError('')
    try {
      const [productData, categoryData] = await Promise.all([
        getAdProducts(selectedCategory || undefined),
        getAdCategories()
      ])
      setProducts(Array.isArray(productData) ? productData : [])
      setCategories(Array.isArray(categoryData) ? categoryData : [])
    } catch (err) {
      setError(err.message)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => { loadCatalog() }, [selectedCategory])

  const categoryName = useMemo(() => Object.fromEntries(categories.map(c => [c.id, c.title])), [categories])

  async function openAddToWishlist(product) {
    setError('')
    setWishlistProduct(product)
    setWishlistId('')
    try {
      const data = await getWishlists()
      const lists = Array.isArray(data) ? data : data.wishlists || []
      setWishlists(lists)
      if (lists.length) setWishlistId(lists[0].id)
    } catch (err) {
      setError(err.message)
    }
  }

  async function handleAddToWishlist() {
    if (!wishlistProduct || !wishlistId) return
    setSaving(true)
    try {
      await addAdProductToWishlist(wishlistProduct.id, wishlistId)
      setWishlistProduct(null)
      setNotice('Карточка добавлена в твой вишлист!')
    } catch (err) {
      setError(err.message)
    } finally {
      setSaving(false)
    }
  }

  function startCreate() {
    setEditingProduct(null)
    setForm(emptyForm)
    setNewCategoryTitle('')
    setError('')
    setIsProductModalOpen(true)
  }

  function closeProductModal() {
    if (saving) return
    setIsProductModalOpen(false)
    setEditingProduct(null)
    setNewCategoryTitle('')
    setError('')
  }

  function startEdit(product) {
    setEditingProduct(product)
    setForm({
      title: product.title || '',
      description: product.description || '',
      image: product.image || '',
      referral_link: product.referral_link || '',
      price: product.price ? String(product.price.amount_minor / 100) : '',
      currency: product.price?.currency || 'EUR',
      categories: (product.categories || []).map(c => c.id)
    })
    setNewCategoryTitle('')
    setError('')
    setIsProductModalOpen(true)
  }

  async function handleSaveProduct(event) {
    event.preventDefault()
    const amount = form.price === '' ? null : Number(form.price)
    if (!form.title.trim() || !form.referral_link.trim() || form.categories.length === 0) {
      setError('Укажи название, ссылку на товар и хотя бы одну категорию.')
      return
    }
    if (amount !== null && (!Number.isFinite(amount) || amount < 0)) {
      setError('Проверь цену.')
      return
    }
    const payload = {
      title: form.title.trim(),
      description: form.description.trim(),
      image: form.image.trim() || null,
      referral_link: form.referral_link.trim(),
      price: amount === null ? null : { amount_minor: Math.round(amount * 100), currency: form.currency },
      // The API expects category names, not category UUIDs.
      categories: categories
        .filter(category => form.categories.includes(category.id))
        .map(category => category.title)
    }
    setSaving(true)
    setError('')
    try {
      if (editingProduct) await updateAdProduct(editingProduct.id, payload)
      else await createAdProduct(payload)
      setEditingProduct(null)
      setForm(emptyForm)
      setIsProductModalOpen(false)
      setNotice(editingProduct ? 'Карточка обновлена.' : 'Карточка создана.')
      await loadCatalog()
    } catch (err) {
      setError(err.message === 'Произошла ошибка. Попробуйте ещё раз.'
        ? 'Не удалось сохранить карточку. Возможно, у аккаунта нет прав администратора (403).'
        : err.message)
    } finally {
      setSaving(false)
    }
  }

  async function handleDelete(product) {
    if (!window.confirm(`Удалить карточку «${product.title}»?`)) return
    try {
      await deleteAdProduct(product.id)
      setNotice('Карточка удалена.')
      await loadCatalog()
    } catch (err) {
      setError(err.message)
    }
  }

  function toggleCategory(id) {
    setForm(current => ({
      ...current,
      categories: current.categories.includes(id)
        ? current.categories.filter(value => value !== id)
        : [...current.categories, id]
    }))
  }

  async function handleAddCategoryToProduct() {
    const title = newCategoryTitle.trim()

    if (!title) {
      setError('Введите название категории.')
      return
    }

    const existing = categories.find(
      category => category.title.toLowerCase() === title.toLowerCase()
    )

    if (existing) {
      if (!form.categories.includes(existing.id)) {
        toggleCategory(existing.id)
      }
      setNewCategoryTitle('')
      setError('')
      return
    }

    setSaving(true)
    setError('')

    try {
      const result = await createAdCategory(title)

      const newCategory = {
        id: result.id,
        title
      }

      setCategories(current => [...current, newCategory])

      setForm(current => ({
        ...current,
        categories: [...current.categories, newCategory.id]
      }))

      setNewCategoryTitle('')
      setNotice(`Категория «${title}» создана.`)
    } catch (err) {
      setError(err.message)
    } finally {
      setSaving(false)
    }
  }

  return (
    <main className="main main--ideas">
      <div className="main__container ideas-page">
        <div className="main__heading">
          <h1>Идеи подарков</h1>
          <p>Подбирай идеи по категориям и добавляй понравившиеся товары в свой вишлист.</p>
        </div>

        <div className="ideas-toolbar">
          {isAdmin && <Button onClick={startCreate}>Добавить карточку</Button>}
          <label>
            Категория
            <select value={selectedCategory} onChange={e => setSelectedCategory(e.target.value)}>
              <option value="">Все категории</option>
              {categories.map(category => <option value={category.id} key={category.id}>{category.title}</option>)}
            </select>
          </label>
        </div>

        {notice && <p className="ideas-notice" role="status">{notice}</p>}
        {error && !isProductModalOpen && <p className="ideas-error" role="alert">{error}</p>}

        {loading ? <p>Загружаем идеи...</p> : products.length === 0 ? (
          <p className="ideas-empty">В этой категории пока нет карточек.</p>
        ) : (
          <div className="ideas-grid">
            {products.map(product => (
              <article className="idea-card" key={product.id}>
                {product.image ? (
                  <img
                    className="idea-card__image"
                    src={product.image}
                    alt={product.title}
                    loading="lazy"
                    onError={e => { e.currentTarget.hidden = true }}
                  />
                ) : <div className="idea-card__image idea-card__image--empty">Изображение не добавлено</div>}
                <div className="idea-card__body">
                  <div className="idea-card__categories">
                    {(product.categories || []).map(category => (
                      <span key={category.id}>{category.title || categoryName[category.id]}</span>
                    ))}
                  </div>
                  <h2>{product.title}</h2>
                  {product.description && <p>{product.description}</p>}
                  {product.price && <strong>{new Intl.NumberFormat('ru-RU', { style: 'currency', currency: product.price.currency }).format(product.price.amount_minor / 100)}</strong>}
                  <a href={product.referral_link} target="_blank" rel="noopener noreferrer">Перейти к товару ↗</a>
                  <Button onClick={() => openAddToWishlist(product)}>Добавить в мой вишлист</Button>
                  {isAdmin && (
                    <div className="idea-card__admin-actions">
                      <Button variant="accent" onClick={() => startEdit(product)}>Изменить</Button>
                      <Button variant="danger" onClick={() => handleDelete(product)}>Удалить</Button>
                    </div>
                  )}
                </div>
              </article>
            ))}
          </div>
        )}

        {isProductModalOpen && isAdmin && (
          <Modal
            title={editingProduct ? 'Редактировать карточку' : 'Добавить карточку'}
            onClose={closeProductModal}
            className="ideas-product-modal"
          >
            <form className="ideas-admin__form" onSubmit={handleSaveProduct}>
              {error && <p className="ideas-error" role="alert">{error}</p>}
              <label>Название<input value={form.title} onChange={e => setForm({...form, title: e.target.value})} required /></label>
              <label>Описание<textarea value={form.description} onChange={e => setForm({...form, description: e.target.value})} rows="3" /></label>
              <label>Ссылка на изображение<input type="url" value={form.image} onChange={e => setForm({...form, image: e.target.value})} placeholder="https://..." /></label>
              <label>Ссылка на товар<input type="url" value={form.referral_link} onChange={e => setForm({...form, referral_link: e.target.value})} required placeholder="https://..." /></label>
              <div className="ideas-admin__price">
                <label>Цена<input type="number" min="0" step="0.01" value={form.price} onChange={e => setForm({...form, price: e.target.value})} /></label>
                <label>Валюта<select value={form.currency} onChange={e => setForm({...form, currency: e.target.value})}><option>EUR</option><option>RUB</option><option>USD</option></select></label>
              </div>

              <fieldset className="ideas-category-picker">
                <legend>Категории (можно выбрать несколько)</legend>
                <div className="ideas-add-category">
                  <input
                    type="text"
                    value={newCategoryTitle}
                    onChange={e => setNewCategoryTitle(e.target.value)}
                    placeholder="Название новой категории"
                    maxLength={80}
                  />
                  <Button
                    type="button"
                    variant="accent"
                    onClick={handleAddCategoryToProduct}
                    disabled={saving || !newCategoryTitle.trim()}
                  >
                    Добавить
                  </Button>
                </div>
                {categories.length === 0 ? (
                  <p>Пока нет категорий.</p>
                ) : (
                  categories.map(category => (
                    <label className="ideas-admin__category" key={category.id}>
                      <input
                        type="checkbox"
                        checked={form.categories.includes(category.id)}
                        onChange={() => toggleCategory(category.id)}
                      />
                      {category.title}
                    </label>
                  ))
                )}
              </fieldset>

              <div className="ideas-admin__actions">
                <Button type="submit" disabled={saving}>
                  {saving ? 'Сохраняем...' : editingProduct ? 'Сохранить изменения' : 'Создать карточку'}
                </Button>
                <Button type="button" variant="accent" onClick={closeProductModal} disabled={saving}>Отмена</Button>
              </div>
            </form>
          </Modal>
        )}

        {wishlistProduct && (
          <Modal title="Добавить вишлист" onClose={() => setWishlistProduct(null)}>
            {wishlists.length === 0 ? <p>Сначала создай свой вишлист.</p> : (
              <>
                <p>Куда добавить «{wishlistProduct.title}»?</p>
                <select className="ideas-modal__select" value={wishlistId} onChange={e => setWishlistId(e.target.value)}>
                  {wishlists.map(list => <option key={list.id} value={list.id}>{list.title}</option>)}
                </select>
                <div className="ideas-admin__actions">
                  <Button onClick={handleAddToWishlist} disabled={saving || !wishlistId}>{saving ? 'Добавляем...' : 'Добавить'}</Button>
                  <Button variant="accent" onClick={() => setWishlistProduct(null)}>Отмена</Button>
                </div>
              </>
            )}
          </Modal>
        )}
      </div>
    </main>
  )
}

export default GiftIdeas
