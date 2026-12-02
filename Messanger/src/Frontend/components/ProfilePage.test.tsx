import { beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter, useLocation } from 'react-router-dom'
import ProfilePage from './ProfilePage'
import type { UserData } from '../types/userData'
import type { ChatItem } from '../types/chatItems'
import { getChatList, getCurrentUser, getOrCreateChat } from '../services/authService'
import { API_URL } from '../services/apiConfig'

vi.mock('../services/authService', () => ({
  getCurrentUser: vi.fn(),
  getChatList: vi.fn(),
  getOrCreateChat: vi.fn(),
  updateProfile: vi.fn(),
}))

vi.mock('./ChatWindow', () => ({
  default: ({
    partnerId,
    onClose,
    onMessageSent,
    onMarkAsRead,
  }: {
    partnerId: number
    onClose: () => void
    onMessageSent?: (text: string) => void
    onMarkAsRead?: (id: number) => void
  }) => (
    <div data-testid="chat-window">
      <span>chat-{partnerId}</span>
      <button onClick={onClose}>close-chat</button>
      <button onClick={() => onMarkAsRead?.(partnerId)}>mark-read</button>
      <button onClick={() => onMessageSent?.('Новое сообщение')}>send-msg</button>
    </div>
  ),
}))

vi.mock('./ProfileModal', () => ({
  default: ({
    user,
    onClose,
  }: {
    user: UserData
    onClose: () => void
  }) => (
    <div data-testid="profile-modal">
      <span>modal-{user.nickName}</span>
      <button onClick={onClose}>close-modal</button>
    </div>
  ),
}))

const currentUser: UserData = {
  id: 1,
  nickName: 'neo',
  firstName: 'Neo',
  surName: 'Anderson',
  avatar: 'me.png',
  birthDate: '1990-01-01',
}

const chats: ChatItem[] = [
  {
    partner_id: 2,
    nickname: 'trinity',
    first_name: 'Trinity',
    sur_name: 'Moss',
    avatar: 'p.png',
    last_message: 'Привет',
    time: new Date().toISOString(),
    unread: 2,
  },
  {
    partner_id: 3,
    nickname: 'morpheus',
    first_name: 'Morpheus',
    sur_name: 'Smith',
    avatar: 'm.png',
    last_message: 'Проснись',
    time: new Date().toISOString(),
    unread: 0,
  },
]

function LocationProbe() {
  const location = useLocation()
  return <div data-testid="location">{location.pathname}</div>
}

const renderPage = () =>
  render(
    <MemoryRouter initialEntries={['/profilePage']}>
      <ProfilePage />
      <LocationProbe />
    </MemoryRouter>,
  )

describe('ProfilePage', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    localStorage.setItem('authToken', 'token')
    vi.mocked(getCurrentUser).mockResolvedValue(currentUser)
    vi.mocked(getChatList).mockResolvedValue(chats)
    vi.mocked(getOrCreateChat).mockResolvedValue({
      partner_id: 5,
      nickname: 'newbie',
      first_name: 'New',
      sur_name: 'User',
      avatar: 'n.png',
      is_new_chat: true,
    })
  })

  it('показывает экран загрузки, затем профиль и список чатов', async () => {
    renderPage()

    expect(screen.getByText('Загрузка...')).toBeInTheDocument()
    expect(await screen.findByText('Trinity Moss')).toBeInTheDocument()
    expect(screen.getByText('Morpheus Smith')).toBeInTheDocument()
    expect(screen.getByText('Привет')).toBeInTheDocument()
    expect(screen.getByText('2')).toBeInTheDocument()
    expect(screen.getByText('@neo')).toBeInTheDocument()
    expect(getCurrentUser).toHaveBeenCalled()
    expect(getChatList).toHaveBeenCalled()
  })

  it('показывает заглушку, если чатов нет', async () => {
    vi.mocked(getChatList).mockResolvedValue([])
    renderPage()

    expect(await screen.findByText('Напишите кому-нибудь :D')).toBeInTheDocument()
  })

  it('при ошибке загрузки возвращает на страницу авторизации', async () => {
    vi.spyOn(console, 'error').mockImplementation(() => {})
    vi.mocked(getCurrentUser).mockRejectedValue(new Error('401'))
    renderPage()

    await waitFor(() => {
      expect(screen.getByTestId('location')).toHaveTextContent('/auth')
    })
  })

  it('открывает чат и сбрасывает счётчик непрочитанных', async () => {
    const userEvents = userEvent.setup()
    renderPage()
    await screen.findByText('Trinity Moss')

    await userEvents.click(screen.getByText('Trinity Moss'))
    expect(screen.getByTestId('chat-window')).toHaveTextContent('chat-2')

    await userEvents.click(screen.getByRole('button', { name: 'mark-read' }))
    await waitFor(() => {
      expect(screen.queryByText('2')).not.toBeInTheDocument()
    })
  })

  it('обновляет последнее сообщение после отправки', async () => {
    const userEvents = userEvent.setup()
    renderPage()
    await screen.findByText('Trinity Moss')

    await userEvents.click(screen.getByText('Trinity Moss'))
    await userEvents.click(screen.getByRole('button', { name: 'send-msg' }))

    expect(screen.getByText('Новое сообщение')).toBeInTheDocument()
  })

  it('закрывает чат по Escape', async () => {
    const userEvents = userEvent.setup()
    renderPage()
    await screen.findByText('Trinity Moss')

    await userEvents.click(screen.getByText('Trinity Moss'))
    fireEvent.keyDown(window, { key: 'Escape' })

    await waitFor(() => {
      expect(screen.queryByTestId('chat-window')).not.toBeInTheDocument()
    })
    expect(
      screen.getByText('Выберите диалог или напишите кому-нибудь :D'),
    ).toBeInTheDocument()
  })

  it('открывает боковое меню и модал профиля', async () => {
    const userEvents = userEvent.setup()
    const { container } = renderPage()
    await screen.findByText('Trinity Moss')

    await userEvents.click(container.querySelector('.burger-btn')!)
    expect(container.querySelector('.side-menu')).toHaveClass('open')

    await userEvents.click(screen.getByRole('button', { name: /Мой профиль/ }))
    expect(screen.getByTestId('profile-modal')).toHaveTextContent('modal-neo')
    expect(container.querySelector('.side-menu')).not.toHaveClass('open')
  })

  it('выходит из аккаунта', async () => {
    const userEvents = userEvent.setup()
    const { container } = renderPage()
    await screen.findByText('Trinity Moss')

    await userEvents.click(container.querySelector('.burger-btn')!)
    await userEvents.click(screen.getByRole('button', { name: /Выйти/ }))

    expect(localStorage.getItem('authToken')).toBeNull()
    expect(screen.getByTestId('location')).toHaveTextContent('/auth')
  })

  it('ищет пользователей с задержкой и начинает новый диалог', async () => {
    const userEvents = userEvent.setup()
    const foundUser: UserData = {
      id: 5,
      nickName: 'newbie',
      firstName: 'New',
      surName: 'User',
      avatar: 'n.png',
      birthDate: '2001-01-01',
    }
    const fetchMock = vi.fn<typeof fetch>().mockResolvedValue({
      ok: true,
      json: async () => [foundUser],
    } as unknown as Response)
    vi.stubGlobal('fetch', fetchMock)

    renderPage()
    await screen.findByText('Trinity Moss')

    await userEvents.type(screen.getByPlaceholderText('@никнейм'), 'new')

    expect(await screen.findByText('Поиск...')).toBeInTheDocument()
    expect(await screen.findByText('New User', {}, { timeout: 2000 })).toBeInTheDocument()
    expect(fetchMock).toHaveBeenCalledWith(
      `${API_URL}/users?search=new`,
      { headers: { Authorization: 'Bearer token' } },
    )

    await userEvents.click(screen.getByText('New User'))

    await waitFor(() => {
      expect(getOrCreateChat).toHaveBeenCalledWith(5)
    })
    expect(await screen.findByText('New User')).toBeInTheDocument()
  })

  it('показывает "не найдено", если поиск не дал результатов', async () => {
    const userEvents = userEvent.setup()
    const fetchMock = vi.fn<typeof fetch>().mockResolvedValue({
      ok: true,
      json: async () => [],
    } as unknown as Response)
    vi.stubGlobal('fetch', fetchMock)

    renderPage()
    await screen.findByText('Trinity Moss')

    await userEvents.type(screen.getByPlaceholderText('@никнейм'), 'nobody')

    expect(
      await screen.findByText('Пользователи не найдены', {}, { timeout: 2000 }),
    ).toBeInTheDocument()
  })
})
