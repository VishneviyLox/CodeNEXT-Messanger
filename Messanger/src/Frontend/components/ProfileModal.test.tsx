import { beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import ProfileModal from './ProfileModal'
import type { UserData } from '../types/userData'
import { updateProfile } from '../services/authService'

vi.mock('../services/authService', () => ({
  updateProfile: vi.fn(),
}))

const yesterday = new Date()
yesterday.setDate(yesterday.getDate() - 1)
yesterday.setHours(12, 30, 0, 0)

const user: UserData = {
  id: 7,
  nickName: 'trinity',
  firstName: 'Trinity',
  surName: 'Moss',
  avatar: 'avatar.png',
  birthDate: '2000-05-15',
  status: 'Свободна',
  is_online: false,
  last_seen: yesterday.toISOString(),
}

const renderModal = (overrides: Partial<Parameters<typeof ProfileModal>[0]> = {}) => {
  const props = {
    user,
    onClose: vi.fn(),
    onCopyNick: vi.fn(),
    copied: false,
    ...overrides,
  }
  return { ...render(<ProfileModal {...props} />), props }
}

describe('ProfileModal', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('показывает данные пользователя в режиме просмотра', () => {
    renderModal()

    expect(screen.getByText('Trinity Moss')).toBeInTheDocument()
    expect(screen.getByText('Свободна')).toBeInTheDocument()
    expect(screen.getByText('id: 7')).toBeInTheDocument()
    expect(screen.getByText('@trinity')).toBeInTheDocument()
    expect(screen.getByText(/15.*2000/)).toBeInTheDocument()
    expect(screen.getByText('был(а) вчера в 12:30')).toBeInTheDocument()
    expect(screen.getByAltText('Avatar')).toHaveAttribute('src', 'avatar.png')
  })

  it('показывает статус "В сети", если пользователь онлайн', () => {
    renderModal({ user: { ...user, is_online: true } })

    expect(screen.getByText('В сети')).toBeInTheDocument()
  })

  it('копирует ник по клику и показывает бейдж', () => {
    const { props, rerender } = renderModal()

    fireEvent.click(screen.getByText('@trinity').closest('.clickable-row')!)
    expect(props.onCopyNick).toHaveBeenCalledTimes(1)

    rerender(
      <ProfileModal
        user={user}
        onClose={props.onClose}
        onCopyNick={props.onCopyNick}
        copied
      />,
    )
    expect(screen.getByText('Скопировано')).toBeInTheDocument()
  })

  it('закрывается по кнопке и по клику на оверлей', () => {
    const { container, props } = renderModal()

    fireEvent.click(container.querySelector('.close-btn')!)
    expect(props.onClose).toHaveBeenCalledTimes(1)

    fireEvent.click(container.querySelector('.modal-overlay')!)
    expect(props.onClose).toHaveBeenCalledTimes(2)
  })

  it('переходит в режим редактирования и сохраняет изменения', async () => {
    const userEvents = userEvent.setup()
    const onUpdateUser = vi.fn()
    const { container } = renderModal({ onUpdateUser })

    await userEvents.click(screen.getByTitle('Редактировать'))

    const firstNameInput = screen.getByDisplayValue('Trinity')
    const statusInput = screen.getByDisplayValue('Свободна')
    await userEvents.clear(firstNameInput)
    await userEvents.type(firstNameInput, 'Neo')
    await userEvents.clear(statusInput)
    await userEvents.type(statusInput, 'Избранный')

    await userEvents.click(screen.getByRole('button', { name: 'Сохранить' }))

    await waitFor(() => {
      expect(updateProfile).toHaveBeenCalledWith({
        firstName: 'Neo',
        surName: 'Moss',
        status: 'Избранный',
        nickName: 'trinity',
        birthDate: '2000-05-15',
        avatar: 'avatar.png',
      })
    })
    expect(onUpdateUser).toHaveBeenCalledWith(
      expect.objectContaining({ firstName: 'Neo', status: 'Избранный' }),
    )
    expect(container.querySelector('.edit-form')).not.toBeInTheDocument()
  })

  it('показывает alert, если сохранить не удалось', async () => {
    const userEvents = userEvent.setup()
    const alertMock = vi.spyOn(window, 'alert').mockImplementation(() => {})
    vi.mocked(updateProfile).mockRejectedValueOnce(new Error('fail'))
    const consoleMock = vi.spyOn(console, 'error').mockImplementation(() => {})
    renderModal()

    await userEvents.click(screen.getByTitle('Редактировать'))
    await userEvents.click(screen.getByRole('button', { name: 'Сохранить' }))

    await waitFor(() => {
      expect(alertMock).toHaveBeenCalledWith('Не удалось сохранить изменения')
    })
    expect(consoleMock).toHaveBeenCalled()
  })

  it('отменяет редактирование по Escape и сбрасывает форму', async () => {
    const userEvents = userEvent.setup()
    renderModal()

    await userEvents.click(screen.getByTitle('Редактировать'))
    const firstNameInput = screen.getByDisplayValue('Trinity')
    await userEvents.clear(firstNameInput)
    await userEvents.type(firstNameInput, 'Изменённое')

    await userEvents.keyboard('{Escape}')

    expect(screen.queryByRole('button', { name: 'Сохранить' })).not.toBeInTheDocument()
    await userEvents.click(screen.getByTitle('Редактировать'))
    expect(screen.getByDisplayValue('Trinity')).toBeInTheDocument()
  })

  it('не показывает кнопку редактирования, если isEditable=false', () => {
    renderModal({ isEditable: false })

    expect(screen.queryByTitle('Редактировать')).not.toBeInTheDocument()
  })
})
