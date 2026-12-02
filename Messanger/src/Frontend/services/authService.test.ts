import { beforeEach, describe, expect, it, vi } from 'vitest'
import {
  registerUser,
  loginUser,
  getCurrentUser,
  updateProfile,
  getChatList,
  getMessagesWithPartner,
  sendMessage,
  getOrCreateChat,
  markMessagesAsRead,
  getUserProfile,
} from './authService'
import { API_URL } from './apiConfig'
import type { RegisterData } from '../types/registerData'

type MockResponse = {
  ok: boolean
  json: () => Promise<unknown>
}

const response = (body: unknown, ok = true): MockResponse => ({
  ok,
  json: async () => body,
})

const mockFetch = () => {
  const fetchMock = vi.fn<typeof fetch>()
  vi.stubGlobal('fetch', fetchMock)
  return fetchMock
}

const registerData: RegisterData = {
  nickname: 'neo',
  firstName: 'Thomas',
  surName: 'Anderson',
  avatar: 'https://example.com/a.png',
  birthDate: '1990-01-01',
  password: 'secret',
}

describe('authService', () => {
  beforeEach(() => {
    localStorage.clear()
  })

  describe('registerUser', () => {
    it('отправляет POST /register и сохраняет токен', async () => {
      const fetchMock = mockFetch()
      fetchMock.mockResolvedValue(response({ token: 'reg-token', id: 1 }) as unknown as Response)

      const result = await registerUser(registerData)

      expect(fetchMock).toHaveBeenCalledWith(`${API_URL}/register`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(registerData),
      })
      expect(result).toEqual({ token: 'reg-token', id: 1 })
      expect(localStorage.getItem('authToken')).toBe('reg-token')
    })

    it('пробрасывает текст ошибки сервера', async () => {
      const fetchMock = mockFetch()
      fetchMock.mockResolvedValue(
        response({ error: 'никнейм уже занят' }, false) as Response,
      )

      await expect(registerUser(registerData)).rejects.toThrow('никнейм уже занят')
      expect(localStorage.getItem('authToken')).toBeNull()
    })

    it('использует запасной текст ошибки, если сервер его не прислал', async () => {
      const fetchMock = mockFetch()
      fetchMock.mockResolvedValue(response({}, false) as unknown as Response)

      await expect(registerUser(registerData)).rejects.toThrow('Ошибка регистрации')
    })
  })

  describe('loginUser', () => {
    it('отправляет данные и сохраняет токен', async () => {
      const fetchMock = mockFetch()
      fetchMock.mockResolvedValue(
        response({ token: 'login-token', user: { id: 2 } }) as Response,
      )

      const result = await loginUser('neo', 'secret')

      expect(fetchMock).toHaveBeenCalledWith(`${API_URL}/login`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ nickname: 'neo', password: 'secret' }),
      })
      expect(result.token).toBe('login-token')
      expect(localStorage.getItem('authToken')).toBe('login-token')
    })

    it('бросает ошибку при неверных данных', async () => {
      const fetchMock = mockFetch()
      fetchMock.mockResolvedValue(response({}, false) as unknown as Response)

      await expect(loginUser('neo', 'wrong')).rejects.toThrow(
        'Неверный логин или пароль',
      )
    })
  })

  describe('getCurrentUser', () => {
    it('требует токен', async () => {
      await expect(getCurrentUser()).rejects.toThrow('Нет токена')
    })

    it('загружает профиль и преобразует поля бэкенда', async () => {
      localStorage.setItem('authToken', 'token')
      const fetchMock = mockFetch()
      fetchMock.mockResolvedValue(
        response({
          user: {
            id: 7,
            nickname: 'trinity',
            first_name: 'Trinity',
            sur_name: 'Moss',
            avatar: 'avatar.png',
            birthDate: '1999-02-03',
            status: 'online',
            is_online: true,
            last_seen: '2026-01-01T10:00:00Z',
          },
        }) as Response,
      )

      const user = await getCurrentUser()

      expect(fetchMock).toHaveBeenCalledWith(`${API_URL}/profile/me`, {
        headers: { Authorization: 'Bearer token' },
      })
      expect(user).toEqual({
        id: 7,
        nickName: 'trinity',
        firstName: 'Trinity',
        surName: 'Moss',
        avatar: 'avatar.png',
        birthDate: '1999-02-03',
        status: 'online',
        is_online: true,
        last_seen: '2026-01-01T10:00:00Z',
      })
    })

    it('бросает ошибку при неуспешном ответе', async () => {
      localStorage.setItem('authToken', 'token')
      const fetchMock = mockFetch()
      fetchMock.mockResolvedValue(response({}, false) as unknown as Response)

      await expect(getCurrentUser()).rejects.toThrow('Ошибка загрузки профиля')
    })
  })

  describe('updateProfile', () => {
    it('отправляет PUT с токеном', async () => {
      localStorage.setItem('authToken', 'token')
      const fetchMock = mockFetch()
      fetchMock.mockResolvedValue(response({ user: { id: 7 } }) as unknown as Response)

      const payload = { firstName: 'New' }
      const result = await updateProfile(payload)

      expect(fetchMock).toHaveBeenCalledWith(`${API_URL}/profile/me`, {
        method: 'PUT',
        headers: {
          'Content-Type': 'application/json',
          Authorization: 'Bearer token',
        },
        body: JSON.stringify(payload),
      })
      expect(result).toEqual({ user: { id: 7 } })
    })

    it('требует токен', async () => {
      await expect(updateProfile({})).rejects.toThrow('Нет токена')
    })

    it('бросает ошибку обновления', async () => {
      localStorage.setItem('authToken', 'token')
      const fetchMock = mockFetch()
      fetchMock.mockResolvedValue(response({}, false) as unknown as Response)

      await expect(updateProfile({})).rejects.toThrow('Ошибка обновления профиля')
    })
  })

  describe('getChatList', () => {
    it('возвращает список чатов', async () => {
      localStorage.setItem('authToken', 'token')
      const fetchMock = mockFetch()
      const chats = [{ partner_id: 1, nickname: 'neo' }]
      fetchMock.mockResolvedValue(response(chats) as unknown as Response)

      const result = await getChatList()

      expect(fetchMock).toHaveBeenCalledWith(`${API_URL}/chats`, {
        headers: {
          Authorization: 'Bearer token',
          'Content-Type': 'application/json',
        },
      })
      expect(result).toEqual(chats)
    })

    it('требует токен', async () => {
      await expect(getChatList()).rejects.toThrow('Нет токена')
    })

    it('бросает ошибку загрузки чатов', async () => {
      localStorage.setItem('authToken', 'token')
      const fetchMock = mockFetch()
      fetchMock.mockResolvedValue(response({}, false) as unknown as Response)

      await expect(getChatList()).rejects.toThrow('Ошибка загрузки чатов')
    })
  })

  describe('getMessagesWithPartner', () => {
    it('запрашивает сообщения по partner_id', async () => {
      localStorage.setItem('authToken', 'token')
      const fetchMock = mockFetch()
      const data = { messages: [{ id: 1 }], partner: { id: 2 } }
      fetchMock.mockResolvedValue(response(data) as unknown as Response)

      const result = await getMessagesWithPartner(2)

      expect(fetchMock).toHaveBeenCalledWith(`${API_URL}/messages?partner_id=2`, {
        headers: { Authorization: 'Bearer token' },
      })
      expect(result).toEqual(data)
    })

    it('требует токен', async () => {
      await expect(getMessagesWithPartner(2)).rejects.toThrow('Нет токена')
    })

    it('бросает ошибку загрузки сообщений', async () => {
      localStorage.setItem('authToken', 'token')
      const fetchMock = mockFetch()
      fetchMock.mockResolvedValue(response({}, false) as unknown as Response)

      await expect(getMessagesWithPartner(2)).rejects.toThrow(
        'Ошибка загрузки сообщений',
      )
    })
  })

  describe('sendMessage', () => {
    it('отправляет сообщение в нужном формате', async () => {
      localStorage.setItem('authToken', 'token')
      const fetchMock = mockFetch()
      fetchMock.mockResolvedValue(response({ status: 'ok' }) as unknown as Response)

      const result = await sendMessage(1, 2, 'привет')

      expect(fetchMock).toHaveBeenCalledWith(`${API_URL}/messages`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          Authorization: 'Bearer token',
        },
        body: JSON.stringify({
          from_user_id: 1,
          to_user_id: 2,
          message: 'привет',
        }),
      })
      expect(result).toEqual({ status: 'ok' })
    })

    it('требует токен', async () => {
      await expect(sendMessage(1, 2, 'привет')).rejects.toThrow('Нет токена')
    })

    it('бросает ошибку отправки', async () => {
      localStorage.setItem('authToken', 'token')
      const fetchMock = mockFetch()
      fetchMock.mockResolvedValue(response({}, false) as unknown as Response)

      await expect(sendMessage(1, 2, 'привет')).rejects.toThrow(
        'Ошибка отправки сообщения',
      )
    })
  })

  describe('getOrCreateChat', () => {
    it('запрашивает чат по partner_id', async () => {
      localStorage.setItem('authToken', 'token')
      const fetchMock = mockFetch()
      fetchMock.mockResolvedValue(
        response({ partner_id: 3, is_new_chat: true }) as Response,
      )

      const result = await getOrCreateChat(3)

      expect(fetchMock).toHaveBeenCalledWith(`${API_URL}/chats/start?partner_id=3`, {
        headers: { Authorization: 'Bearer token' },
      })
      expect(result.is_new_chat).toBe(true)
    })

    it('требует токен', async () => {
      await expect(getOrCreateChat(3)).rejects.toThrow('Нет токена')
    })

    it('бросает ошибку диалога', async () => {
      localStorage.setItem('authToken', 'token')
      const fetchMock = mockFetch()
      fetchMock.mockResolvedValue(response({}, false) as unknown as Response)

      await expect(getOrCreateChat(3)).rejects.toThrow('Ошибка диалога')
    })
  })

  describe('markMessagesAsRead', () => {
    it('отправляет POST на /messages/read', async () => {
      localStorage.setItem('authToken', 'token')
      const fetchMock = mockFetch()
      fetchMock.mockResolvedValue(response({ status: 'ok' }) as unknown as Response)

      await markMessagesAsRead(9)

      expect(fetchMock).toHaveBeenCalledWith(`${API_URL}/messages/read?partner_id=9`, {
        method: 'POST',
        headers: { Authorization: 'Bearer token' },
      })
    })

    it('требует токен', async () => {
      await expect(markMessagesAsRead(9)).rejects.toThrow('Нет токена')
    })
  })

  describe('getUserProfile', () => {
    it('загружает и преобразует чужой профиль', async () => {
      localStorage.setItem('authToken', 'token')
      const fetchMock = mockFetch()
      fetchMock.mockResolvedValue(
        response({
          user: {
            id: 4,
            nickname: 'morpheus',
            first_name: 'Morpheus',
            sur_name: 'Smith',
            avatar: 'm.png',
            birthDate: '1980-05-05',
            status: 'free',
            is_online: false,
            last_seen: '2025-12-31T23:59:00Z',
          },
        }) as Response,
      )

      const user = await getUserProfile(4)

      expect(fetchMock).toHaveBeenCalledWith(`${API_URL}/users/4/profile`, {
        headers: { Authorization: 'Bearer token' },
      })
      expect(user.nickName).toBe('morpheus')
      expect(user.firstName).toBe('Morpheus')
      expect(user.is_online).toBe(false)
    })

    it('требует токен', async () => {
      await expect(getUserProfile(4)).rejects.toThrow('Нет токена')
    })

    it('бросает ошибку загрузки профиля', async () => {
      localStorage.setItem('authToken', 'token')
      const fetchMock = mockFetch()
      fetchMock.mockResolvedValue(response({}, false) as unknown as Response)

      await expect(getUserProfile(4)).rejects.toThrow('Ошибка загрузки профиля')
    })
  })
})
