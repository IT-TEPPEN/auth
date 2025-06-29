import { useState, useCallback } from 'react'
import type { UserCredentials, AuthState } from '../domain/entities'
import { AuthService } from '../domain/services'

// Custom hook for authentication management
export const useAuth = (authService: AuthService) => {
  const [authState, setAuthState] = useState<AuthState>({
    isAuthenticated: false,
    user: null,
    session: null,
    loading: false,
    error: null
  })

  const login = useCallback(async (credentials: UserCredentials) => {
    setAuthState(prev => ({ ...prev, loading: true, error: null }))
    
    try {
      const { user, token } = await authService.login(credentials)
      
      // Create session object
      const session = {
        userId: user.id,
        token: {
          accessToken: token,
          refreshToken: '', // Would be provided by backend
          expiresAt: new Date(Date.now() + 24 * 60 * 60 * 1000) // 24 hours
        },
        createdAt: new Date()
      }
      
      setAuthState({
        isAuthenticated: true,
        user,
        session,
        loading: false,
        error: null
      })
    } catch (error) {
      setAuthState(prev => ({
        ...prev,
        loading: false,
        error: error instanceof Error ? error.message : 'Login failed'
      }))
    }
  }, [authService])

  const logout = useCallback(async () => {
    setAuthState(prev => ({ ...prev, loading: true }))
    
    try {
      await authService.logout()
      setAuthState({
        isAuthenticated: false,
        user: null,
        session: null,
        loading: false,
        error: null
      })
    } catch (error) {
      setAuthState(prev => ({
        ...prev,
        loading: false,
        error: error instanceof Error ? error.message : 'Logout failed'
      }))
    }
  }, [authService])

  const clearError = useCallback(() => {
    setAuthState(prev => ({ ...prev, error: null }))
  }, [])

  return {
    ...authState,
    login,
    logout,
    clearError
  }
}