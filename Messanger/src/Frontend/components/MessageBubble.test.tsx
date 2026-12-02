import { describe, expect, it } from 'vitest'
import { render, screen } from '@testing-library/react'
import MessageBubble from './MessageBubble'
import type { Message } from '../types/message'

const message: Message = {
  id: 1,
  from_user_id: 10,
  to_user_id: 20,
  message: 'Привет, мир!',
  date: new Date(2024, 2, 15, 14, 5, 0).toISOString(),
}

describe('MessageBubble', () => {
  it('рисует моё сообщение без аватара и с правильным классом', () => {
    const { container } = render(
      <MessageBubble message={message} isMyMessage myAvatar="me.png" />,
    )

    expect(screen.getByText('Привет, мир!')).toBeInTheDocument()
    expect(screen.getAllByText('14:05')).toHaveLength(2)
    expect(container.querySelector('.message-bubble')).toHaveClass('my-message')
    expect(container.querySelector('.message-bubble')).not.toHaveClass(
      'partner-message',
    )
    expect(screen.queryByAltText('Avatar')).not.toBeInTheDocument()
  })

  it('рисует сообщение собеседника с аватаром', () => {
    const { container } = render(
      <MessageBubble
        message={message}
        isMyMessage={false}
        partnerAvatar="partner.png"
      />,
    )

    expect(container.querySelector('.message-bubble')).toHaveClass(
      'partner-message',
    )
    expect(screen.getByAltText('Avatar')).toHaveAttribute('src', 'partner.png')
  })

  it('не рисует аватар собеседника, если ссылки нет', () => {
    render(<MessageBubble message={message} isMyMessage={false} />)

    expect(screen.queryByAltText('Avatar')).not.toBeInTheDocument()
  })
})
