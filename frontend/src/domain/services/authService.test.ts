import { describe, it, expect, vi, beforeEach } from 'vitest'
import { AuthService } from './authService'
import type { AuthRepository } from '../repositories'
import type { UserCredentials, UserRegistration } from '../entities'

describe('AuthService', () => {
  let authService: AuthService
  let mockAuthRepository: AuthRepository

  beforeEach(() => {
    mockAuthRepository = {
      login: vi.fn(),
      logout: vi.fn(),
      refreshToken: vi.fn(),
      validateToken: vi.fn(),
      resetPassword: vi.fn(),
      changePassword: vi.fn(),
    }
    authService = new AuthService(mockAuthRepository)
  })

  describe('login', () => {
    const validCredentials: UserCredentials = {
      email: 'test@example.com',
      password: 'password123'
    }

    it('successfully logs in with valid credentials', async () => {
      const mockResult = {
        user: {
          id: '1',
          email: 'test@example.com',
          name: 'Test User',
          createdAt: new Date(),
          updatedAt: new Date()
        },
        token: 'mock-token'
      }
      
      vi.mocked(mockAuthRepository.login).mockResolvedValue(mockResult)

      const result = await authService.login(validCredentials)
      
      expect(result).toEqual(mockResult)
      expect(mockAuthRepository.login).toHaveBeenCalledWith(validCredentials)
    })

    it('throws error for empty email', async () => {
      const invalidCredentials = { email: '', password: 'password123' }
      
      await expect(authService.login(invalidCredentials))
        .rejects.toThrow('Email and password are required')
    })

    it('throws error for empty password', async () => {
      const invalidCredentials = { email: 'test@example.com', password: '' }
      
      await expect(authService.login(invalidCredentials))
        .rejects.toThrow('Email and password are required')
    })

    it('throws error for invalid email format', async () => {
      const invalidCredentials = { email: 'invalid-email', password: 'password123' }
      
      await expect(authService.login(invalidCredentials))
        .rejects.toThrow('Invalid email format')
    })

    it('throws error for password too short', async () => {
      const invalidCredentials = { email: 'test@example.com', password: '123' }
      
      await expect(authService.login(invalidCredentials))
        .rejects.toThrow('Password must be at least 8 characters long')
    })

    it('handles repository login failure', async () => {
      vi.mocked(mockAuthRepository.login).mockRejectedValue(new Error('Network error'))
      
      await expect(authService.login(validCredentials))
        .rejects.toThrow('Login failed: Invalid credentials')
    })
  })

  describe('logout', () => {
    it('calls repository logout', async () => {
      await authService.logout()
      expect(mockAuthRepository.logout).toHaveBeenCalled()
    })
  })

  describe('register', () => {
    it('validates registration data', async () => {
      const validRegistration: UserRegistration = {
        email: 'test@example.com',
        password: 'password123',
        name: 'Test User'
      }
      
      await expect(authService.register(validRegistration))
        .rejects.toThrow('Registration not implemented - this is a sample service')
    })

    it('throws error for empty name', async () => {
      const invalidRegistration: UserRegistration = {
        email: 'test@example.com',
        password: 'password123',
        name: ''
      }
      
      await expect(authService.register(invalidRegistration))
        .rejects.toThrow('Name is required')
    })

    it('throws error for name too long', async () => {
      const invalidRegistration: UserRegistration = {
        email: 'test@example.com',
        password: 'password123',
        name: 'a'.repeat(101)
      }
      
      await expect(authService.register(invalidRegistration))
        .rejects.toThrow('Name must be less than 100 characters')
    })
  })
})