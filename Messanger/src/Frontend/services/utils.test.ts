import { afterEach, describe, expect, it, vi } from 'vitest'
import { formatLastSeen, markMessagesAsRead } from './utils'
import { API_URL } from './apiConfig'

describe('formatLastSeen', () => {
  afterEach(() => {
    vi.useRealTimers()
  })

  it('возвращает заглушку, если даты нет', () => {
    expect(formatLastSeen(undefined)).toBe('Был(а) давно')
    expect(formatLastSeen('')).toBe('Был(а) давно')
  })

  it('показывает время для сегодняшнего визита', () => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date(2024, 2, 15, 18, 0, 0))

    const today = new Date(2024, 2, 15, 9, 5, 0).toISOString()

    expect(formatLastSeen(today)).toBe('был(а) сегодня в 09:05')
  })

  it('показывает "вчера" для вчерашнего визита', () => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date(2024, 2, 15, 18, 0, 0))

    const yesterday = new Date(2024, 2, 14, 23, 45, 0).toISOString()

    expect(formatLastSeen(yesterday)).toBe('был(а) вчера в 23:45')
  })

  it('показывает дату для более старых визитов', () => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date(2024, 2, 15, 18, 0, 0))

    const oldDate = new Date(2024, 0, 10, 8, 30, 0).toISOString()

    expect(formatLastSeen(oldDate)).toBe('был(а) 10 января в 08:30')
  })
})

describe('markMessagesAsRead (utils)', () => {
  it('отправляет POST с токеном', async () => {
    localStorage.setItem('authToken', 'token')
    const fetchMock = vi.fn<typeof fetch>().mockResolvedValue({} as Response)
    vi.stubGlobal('fetch', fetchMock)

    await markMessagesAsRead(42)

    expect(fetchMock).toHaveBeenCalledWith(
      `${API_URL}/messages/read?partner_id=42`,
      {
        method: 'POST',
        headers: { Authorization: 'Bearer token' },
      },
    )
  })
})
