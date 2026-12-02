import { beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import ChatWindow from './ChatWindow'
import type { UserData } from '../types/userData'
import {
  getMessagesWithPartner,
  markMessagesAsRead,
  sendMessage,
  getUserProfile,
} from '../services/authService'

vi.mock('../services/authService', () => ({
  getMessagesWithPartner: vi.fn(),
  sendMessage: vi.fn(),
  markMessagesAsRead: vi.fn(),
  getUserProfile: vi.fn(),
  updateProfile: vi.fn(),
}))

const currentUser: UserData = {
  id: 1,
  nickName: 'neo',
  firstName: 'Neo',
  surName: 'Anderson',
  avatar: 'me.png',
  birthDate: '1990-01-01',
}

const partner = {
  id: 2,
  nickname: 'trinity',
  first_name: 'Trinity',
  sur_name: 'Moss',
  avatar: 'partner.png',
  is_online: true,
  last_seen: new Date().toISOString(),
}

const partnerProfile: UserData = {
  id: 2,
  nickName: 'trinity',
  firstName: 'Trinity',
  surName: 'Moss',
  avatar: 'partner.png',
  birthDate: '1999-02-03',
  status: 'free',
  is_online: true,
  last_seen: new Date().toISOString(),
}

const today = new Date()
const yesterday = new Date()
yesterday.setDate(yesterday.getDate() - 1)

const messages = [
  {
    id: 1,
    from_user_id: 2,
    to_user_id: 1,
    message: 'Привет, Neo',
    date: today.toISOString(),
  },
  {
    id: 2,
    from_user_id: 1,
    to_user_id: 2,
    message: 'Привет, Trinity',
    date: yesterday.toISOString(),
  },
]

const renderChat = (onMarkAsRead = vi.fn()) => {
  const onClose = vi.fn()
  const onMessageSent = vi.fn()
  const result = render(
    <ChatWindow
      partnerId={2}
      currentUser={currentUser}
      onClose={onClose}
      onMessageSent={onMessageSent}
      onMarkAsRead={onMarkAsRead}
    />,
  )
  return { ...result, onClose, onMessageSent, onMarkAsRead }
}

describe('ChatWindow', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    vi.mocked(getMessagesWithPartner).mockResolvedValue({
      messages,
      partner,
    })
    vi.mocked(getUserProfile).mockResolvedValue(partnerProfile)
    vi.mocked(sendMessage).mockResolvedValue({ status: 'ok' })
    vi.mocked(markMessagesAsRead).mockResolvedValue(undefined)
  })

  it('загружает сообщения, партнёра и отмечает прочитанным', async () => {
    const { onMarkAsRead } = renderChat()

    expect(await screen.findByText('Привет, Neo')).toBeInTheDocument()
    expect(screen.getByText('Привет, Trinity')).toBeInTheDocument()
    expect(screen.getByText('Trinity Moss')).toBeInTheDocument()
    expect(screen.getByText('В сети')).toBeInTheDocument()
    expect(getMessagesWithPartner).toHaveBeenCalledWith(2)
    expect(getUserProfile).toHaveBeenCalledWith(2)
    expect(markMessagesAsRead).toHaveBeenCalledWith(2)
    expect(onMarkAsRead).toHaveBeenCalledWith(2)
  })

  it('показывает разделители дат "Сегодня" и "Вчера"', async () => {
    renderChat()

    expect(await screen.findByText('Сегодня')).toBeInTheDocument()
    expect(screen.getByText('Вчера')).toBeInTheDocument()
  })

  it('отправляет сообщение по кнопке и очищает поле', async () => {
    const userEvents = userEvent.setup()
    const { container, onMessageSent } = renderChat()
    await screen.findByText('Привет, Neo')

    const input = screen.getByPlaceholderText('Напишите сообщение...')
    await userEvents.type(input, 'Я в матрице')
    await userEvents.click(container.querySelector('.chat-input-area button')!)

    await waitFor(() => {
      expect(sendMessage).toHaveBeenCalledWith(1, 2, 'Я в матрице')
    })
    expect(onMessageSent).toHaveBeenCalledWith('Я в матрице')
    expect(input).toHaveValue('')
    expect(getMessagesWithPartner).toHaveBeenCalledTimes(2)
  })

  it('отправляет сообщение по Enter', async () => {
    const userEvents = userEvent.setup()
    renderChat()
    await screen.findByText('Привет, Neo')

    const input = screen.getByPlaceholderText('Напишите сообщение...')
    await userEvents.type(input, 'Enter message{Enter}')

    await waitFor(() => {
      expect(sendMessage).toHaveBeenCalledWith(1, 2, 'Enter message')
    })
  })

  it('не отправляет пустое сообщение: кнопка заблокирована', async () => {
    const { container } = renderChat()
    await screen.findByText('Привет, Neo')

    const button = container.querySelector('.chat-input-area button')!
    expect(button).toBeDisabled()

    fireEvent.keyDown(screen.getByPlaceholderText('Напишите сообщение...'), {
      key: 'Enter',
    })
    expect(sendMessage).not.toHaveBeenCalled()
  })

  it('закрывает чат по кнопке', async () => {
    const { container, onClose } = renderChat()
    await screen.findByText('Привет, Neo')

    fireEvent.click(container.querySelector('.close-chat-btn')!)
    expect(onClose).toHaveBeenCalledTimes(1)
  })

  it('открывает профиль партнёра и копирует ник', async () => {
    const writeText = vi.fn().mockResolvedValue(undefined)
    Object.defineProperty(navigator, 'clipboard', {
      value: { writeText },
      configurable: true,
    })
    const { container } = renderChat()
    await screen.findByText('Привет, Neo')

    fireEvent.click(container.querySelector('.chat-header-info')!)
    expect(await screen.findByText('@trinity')).toBeInTheDocument()

    fireEvent.click(screen.getByText('@trinity').closest('.clickable-row')!)
    expect(writeText).toHaveBeenCalledWith('trinity')
    expect(screen.getByText('Скопировано')).toBeInTheDocument()
  })

  it('использует краткие данные партнёра, если полный профиль не загрузился', async () => {
    vi.mocked(getUserProfile).mockRejectedValue(new Error('fail'))
    const consoleMock = vi.spyOn(console, 'error').mockImplementation(() => {})
    const { container } = renderChat()
    await screen.findByText('Привет, Neo')

    fireEvent.click(container.querySelector('.chat-header-info')!)
    expect(await screen.findByText('@trinity')).toBeInTheDocument()
    expect(consoleMock).toHaveBeenCalled()
  })

  it('логирует ошибку загрузки и не падает', async () => {
    vi.mocked(getMessagesWithPartner).mockRejectedValue(new Error('network'))
    const consoleMock = vi.spyOn(console, 'error').mockImplementation(() => {})

    renderChat()

    await waitFor(() => {
      expect(consoleMock).toHaveBeenCalledWith('Ошибка загрузки:', expect.any(Error))
    })
    expect(screen.getByText('Загрузка...')).toBeInTheDocument()
  })
})
