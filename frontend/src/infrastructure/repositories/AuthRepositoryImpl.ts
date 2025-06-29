import type { User, UserCredentials } from '../../domain/entities'
import type { AuthRepository } from '../../domain/repositories'
import { apiClient } from '../api/client'

// Implementation of AuthRepository using HTTP API
export class AuthRepositoryImpl implements AuthRepository {
  async login(credentials: UserCredentials): Promise<{ user: User; token: string }> {
    try {
      const response = await apiClient.post<{ user: User; token: string }>('/auth/login', credentials)
      return response
    } catch (error) {
      throw new Error('Authentication failed')
    }
  }

  async logout(): Promise<void> {
    try {
      await apiClient.post('/auth/logout')
    } catch (error) {
      // Logout should not fail from user perspective
      console.warn('Logout request failed:', error)
    }
  }

  async refreshToken(token: string): Promise<string> {
    try {
      const response = await apiClient.post<{ token: string }>('/auth/refresh', { token })
      return response.token
    } catch (error) {
      throw new Error('Token refresh failed')
    }
  }

  async validateToken(token: string): Promise<boolean> {
    try {
      await apiClient.get('/auth/validate', {
        'Authorization': `Bearer ${token}`
      })
      return true
    } catch (error) {
      return false
    }
  }

  async resetPassword(email: string): Promise<void> {
    try {
      await apiClient.post('/auth/reset-password', { email })
    } catch (error) {
      throw new Error('Password reset failed')
    }
  }

  async changePassword(oldPassword: string, newPassword: string): Promise<void> {
    try {
      await apiClient.post('/auth/change-password', { oldPassword, newPassword })
    } catch (error) {
      throw new Error('Password change failed')
    }
  }
}