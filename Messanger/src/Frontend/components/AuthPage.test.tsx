import { beforeEach, describe, expect, it, vi } from 'vitest'
import { render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter, useLocation } from 'react-router-dom'
import AuthPage from './AuthPage'
import { loginUser, registerUser } from '../services/authService'

vi.mock('../services/authService', () => ({
  registerUser: vi.fn(),
  loginUser: vi.fn(),
}))

function LocationProbe() {
  const location = useLocation()
  return <div data-testid="location">{location.pathname}</div>
}

const renderPage = () =>
  render(
    <MemoryRouter initialEntries={['/auth']}>
      <AuthPage />
      <LocationProbe />
    </MemoryRouter>,
  )

const getRegisterForm = () =>
  screen.getByRole('heading', { name: 'Создать аккаунт' }).closest('form')!

const getLoginForm = () =>
  screen.getByRole('heading', { name: 'Войти' }).closest('form')!

describe('AuthPage (подключённая к API)', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    vi.mocked(registerUser).mockResolvedValue({})
    vi.mocked(loginUser).mockResolvedValue({
      token: 'token',
      user: {
        id: 1,
        nickName: 'neo',
        firstName: 'Neo',
        surName: 'Anderson',
        avatar: '',
        birthDate: '1990-01-01',
      },
    })
  })

  it('переключает панели входа и регистрации', async () => {
    const userEvents = userEvent.setup()
    const { container } = renderPage()

    const containerEl = container.querySelector('.container')!
    expect(containerEl).not.toHaveClass('active')

    await userEvents.click(container.querySelector('#register')!)
    expect(containerEl).toHaveClass('active')

    await userEvents.click(container.querySelector('#login')!)
    expect(containerEl).not.toHaveClass('active')
  })

  it('регистрирует пользователя и переходит в профиль', async () => {
    const userEvents = userEvent.setup()
    renderPage()
    const form = getRegisterForm()

    await userEvents.type(within(form).getByPlaceholderText('Никнейм'), 'neo')
    await userEvents.type(within(form).getByPlaceholderText('Имя'), 'Neo')
    await userEvents.type(within(form).getByPlaceholderText('Фамилия'), 'Anderson')
    await userEvents.type(
      within(form).getByPlaceholderText('Вставьте ссылку для фотографии профиля'),
      'avatar.png',
    )
    await userEvents.type(
      within(form).getByPlaceholderText('Пароль'),
      'secret',
    )
    fireEventDate(form.querySelector('input[type="date"]')!)
    await userEvents.click(
      within(form).getByRole('button', { name: 'Зарегистрироваться' }),
    )

    await waitFor(() => {
      expect(registerUser).toHaveBeenCalledWith({
        nickname: 'neo',
        firstName: 'Neo',
        surName: 'Anderson',
        avatar: 'avatar.png',
        birthDate: '1990-01-01',
        password: 'secret',
      })
    })
    expect(screen.getByTestId('location')).toHaveTextContent('/profilePage')
  })

  it('показывает ошибку регистрации от бэкенда', async () => {
    const userEvents = userEvent.setup()
    const consoleMock = vi.spyOn(console, 'error').mockImplementation(() => {})
    vi.mocked(registerUser).mockRejectedValue(new Error('никнейм уже занят'))
    renderPage()

    await userEvents.click(
      within(getRegisterForm()).getByRole('button', {
        name: 'Зарегистрироваться',
      }),
    )

    expect(await screen.findByText('никнейм уже занят')).toBeInTheDocument()
    expect(consoleMock).toHaveBeenCalled()
    expect(screen.getByTestId('location')).toHaveTextContent('/auth')
  })

  it('показывает запасную ошибку, если сообщение пустое', async () => {
    const userEvents = userEvent.setup()
    vi.spyOn(console, 'error').mockImplementation(() => {})
    vi.mocked(registerUser).mockRejectedValue(new Error(''))
    renderPage()

    await userEvents.click(
      within(getRegisterForm()).getByRole('button', {
        name: 'Зарегистрироваться',
      }),
    )

    expect(await screen.findByText('Ошибка при регистрации')).toBeInTheDocument()
  })

  it('выполняет вход и переходит в профиль', async () => {
    const userEvents = userEvent.setup()
    renderPage()
    const form = getLoginForm()

    await userEvents.type(within(form).getByPlaceholderText('Никнейм'), 'neo')
    await userEvents.type(within(form).getByPlaceholderText('Пароль'), 'secret')
    await userEvents.click(within(form).getByRole('button', { name: 'Войти' }))

    await waitFor(() => {
      expect(loginUser).toHaveBeenCalledWith('neo', 'secret')
    })
    expect(screen.getByTestId('location')).toHaveTextContent('/profilePage')
  })

  it('показывает ошибку входа', async () => {
    const userEvents = userEvent.setup()
    vi.spyOn(console, 'error').mockImplementation(() => {})
    vi.mocked(loginUser).mockRejectedValue(new Error('Неверный пароль'))
    renderPage()

    await userEvents.click(
      within(getLoginForm()).getByRole('button', { name: 'Войти' }),
    )

    expect(await screen.findByText('Неверный пароль')).toBeInTheDocument()
    expect(screen.getByTestId('location')).toHaveTextContent('/auth')
  })

  it('переходит на предпросмотр', async () => {
    const userEvents = userEvent.setup()
    renderPage()

    await userEvents.click(screen.getByRole('button', { name: 'Предпросмотр' }))

    expect(screen.getByTestId('location')).toHaveTextContent('/auth/preview')
  })
})

function fireEventDate(input: HTMLInputElement) {
  const setter = Object.getOwnPropertyDescriptor(
    window.HTMLInputElement.prototype,
    'value',
  )?.set
  setter?.call(input, '1990-01-01')
  input.dispatchEvent(new Event('input', { bubbles: true }))
}
