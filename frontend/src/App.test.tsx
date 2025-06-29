import { render, screen } from '@testing-library/react'
import { describe, it, expect } from 'vitest'
import App from './App'

describe('App', () => {
  it('renders Hello World', () => {
    render(<App />)
    expect(screen.getByText('Hello World')).toBeInTheDocument()
  })

  it('renders OIDC Auth Development Environment text', () => {
    render(<App />)
    expect(screen.getByText('OIDC Auth Development Environment')).toBeInTheDocument()
  })
})