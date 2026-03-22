import { useEffect, useMemo, useState } from 'react'
import { fetchCategories } from '../api/categories'
import { fetchListings } from '../api/listings'
import { ListingRow } from '../components/ListingRow'
import type { Category, ListingsPageData } from '../types'
import { getErrorMessage } from '../utils'

export function ListingsPage() {
  const [categories, setCategories] = useState<Category[]>([])
  const [data, setData] = useState<ListingsPageData>({ page: 1, page_size: 20, total: 0, items: [] })
  const [keyword, setKeyword] = useState('')
  const [categoryId, setCategoryId] = useState('')
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const queryParams = useMemo(
    () => ({ keyword: keyword || undefined, category_id: categoryId ? Number(categoryId) : undefined, page: 1, page_size: 20 }),
    [keyword, categoryId],
  )

  useEffect(() => {
    fetchCategories().then(setCategories).catch(() => undefined)
  }, [])

  useEffect(() => {
    setLoading(true)
    setError('')
    fetchListings(queryParams)
      .then(setData)
      .catch((err) => setError(getErrorMessage(err)))
      .finally(() => setLoading(false))
  }, [queryParams])

  return (
    <section>
      <div className="hero-block">
        <div>
          <p className="eyebrow">旧物集市</p>
          <h1>二手市场</h1>
          <p className="subtle-text">浏览商品、筛选分类、找到合适的旧物。</p>
        </div>
      </div>

      <div className="toolbar">
        <input value={keyword} onChange={(e) => setKeyword(e.target.value)} placeholder="搜索商品关键词" />
        <select value={categoryId} onChange={(e) => setCategoryId(e.target.value)}>
          <option value="">全部分类</option>
          {categories.map((category) => (
            <option key={category.id} value={category.id}>
              {category.name}
            </option>
          ))}
        </select>
      </div>

      {loading ? <div className="empty-state">正在加载商品...</div> : null}
      {error ? <div className="error-text">{error}</div> : null}

      <div className="listing-list">
        {data.items.map((listing) => (
          <ListingRow key={listing.id} listing={listing} />
        ))}
      </div>

      {!loading && !data.items.length ? <div className="empty-state">暂无符合条件的商品</div> : null}
    </section>
  )
}
