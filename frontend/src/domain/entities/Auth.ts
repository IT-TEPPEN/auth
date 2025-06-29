// Authentication-related entities
export interface AuthToken {
  readonly accessToken: string
  readonly refreshToken: string
  readonly expiresAt: Date
}

export interface AuthSession {
  readonly userId: string
  readonly token: AuthToken
  readonly createdAt: Date
}

// Authentication state
export interface AuthState {
  readonly isAuthenticated: boolean
  readonly user: import('./User').User | null
  readonly session: AuthSession | null
  readonly loading: boolean
  readonly error: string | null
}

// Login/Logout events
export interface LoginSuccessEvent {
  readonly type: 'LOGIN_SUCCESS'
  readonly userId: string
  readonly timestamp: Date
}

export interface LogoutEvent {
  readonly type: 'LOGOUT'
  readonly userId: string
  readonly timestamp: Date
}