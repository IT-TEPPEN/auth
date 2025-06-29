import { renderHook, act } from '@testing-library/react'
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { useAuth } from './useAuth'
import { AuthService } from '../domain/services'
import type { UserCredentials } from '../domain/entities'

describe('useAuth', () => {
  let mockAuthService: AuthService

  beforeEach(() => {
    mockAuthService = {
      login: vi.fn(),
      logout: vi.fn(),
      register: vi.fn()
    } as any
  })

  it('initializes with default state', () => {
    const { result } = renderHook(() => useAuth(mockAuthService))

    expect(result.current.isAuthenticated).toBe(false)
    expect(result.current.user).toBeNull()
    expect(result.current.session).toBeNull()
    expect(result.current.loading).toBe(false)
    expect(result.current.error).toBeNull()
  })

  describe('login', () => {
    it('successfully logs in user', async () => {
      const mockUser = {
        id: '1',
        email: 'test@example.com',
        name: 'Test User',
        createdAt: new Date(),
        updatedAt: new Date()
      }
      const mockToken = 'mock-token'

      vi.mocked(mockAuthService.login).mockResolvedValue({
        user: mockUser,
        token: mockToken
      })

      const { result } = renderHook(() => useAuth(mockAuthService))
      const credentials: UserCredentials = {
        email: 'test@example.com',
        password: 'password123'
      }

      await act(async () => {
        await result.current.login(credentials)
      })

      expect(result.current.isAuthenticated).toBe(true)
      expect(result.current.user).toEqual(mockUser)
      expect(result.current.session?.userId).toBe(mockUser.id)
      expect(result.current.session?.token.accessToken).toBe(mockToken)
      expect(result.current.loading).toBe(false)
      expect(result.current.error).toBeNull()
    })

    it('handles login failure', async () => {
      const errorMessage = 'Invalid credentials'
      vi.mocked(mockAuthService.login).mockRejectedValue(new Error(errorMessage))

      const { result } = renderHook(() => useAuth(mockAuthService))
      const credentials: UserCredentials = {
        email: 'wrong@example.com',
        password: 'wrongpassword'
      }

      await act(async () => {
        await result.current.login(credentials)
      })

      expect(result.current.isAuthenticated).toBe(false)
      expect(result.current.user).toBeNull()
      expect(result.current.loading).toBe(false)
      expect(result.current.error).toBe(errorMessage)
    })

    it('sets loading state during login', async () => {
      let resolveLogin: (value: { user: any; token: string }) => void
      const loginPromise = new Promise<{ user: any; token: string }>(resolve => {
        resolveLogin = resolve
      })
      vi.mocked(mockAuthService.login).mockReturnValue(loginPromise)

      const { result } = renderHook(() => useAuth(mockAuthService))

      act(() => {
        result.current.login({ email: 'test@example.com', password: 'password' })
      })

      expect(result.current.loading).toBe(true)

      await act(async () => {
        resolveLogin!({
          user: { id: '1', email: 'test@example.com', name: 'Test', createdAt: new Date(), updatedAt: new Date() },
          token: 'token'
        })
        await loginPromise
      })

      expect(result.current.loading).toBe(false)
    })
  })

  describe('logout', () => {
    it('successfully logs out user', async () => {
      // First login
      const mockUser = {
        id: '1',
        email: 'test@example.com',
        name: 'Test User',
        createdAt: new Date(),
        updatedAt: new Date()
      }
      vi.mocked(mockAuthService.login).mockResolvedValue({
        user: mockUser,
        token: 'token'
      })
      vi.mocked(mockAuthService.logout).mockResolvedValue()

      const { result } = renderHook(() => useAuth(mockAuthService))

      await act(async () => {
        await result.current.login({ email: 'test@example.com', password: 'password' })
      })

      expect(result.current.isAuthenticated).toBe(true)

      // Then logout
      await act(async () => {
        await result.current.logout()
      })

      expect(result.current.isAuthenticated).toBe(false)
      expect(result.current.user).toBeNull()
      expect(result.current.session).toBeNull()
      expect(result.current.loading).toBe(false)
      expect(result.current.error).toBeNull()
    })
  })

  describe('clearError', () => {
    it('clears error state', async () => {
      vi.mocked(mockAuthService.login).mockRejectedValue(new Error('Login failed'))

      const { result } = renderHook(() => useAuth(mockAuthService))

      await act(async () => {
        await result.current.login({ email: 'test@example.com', password: 'wrong' })
      })

      expect(result.current.error).toBe('Login failed')

      act(() => {
        result.current.clearError()
      })

      expect(result.current.error).toBeNull()
    })
  })
})