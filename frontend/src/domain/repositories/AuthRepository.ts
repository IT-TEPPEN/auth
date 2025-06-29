import type { User, UserCredentials, UserRegistration } from '../entities'

// Repository interface for user operations
export interface UserRepository {
  findById(id: string): Promise<User | null>
  findByEmail(email: string): Promise<User | null>
  create(userData: UserRegistration): Promise<User>
  update(id: string, userData: Partial<Omit<User, 'id' | 'createdAt'>>): Promise<User>
  delete(id: string): Promise<void>
}

// Repository interface for authentication operations
export interface AuthRepository {
  login(credentials: UserCredentials): Promise<{ user: User; token: string }>
  logout(): Promise<void>
  refreshToken(token: string): Promise<string>
  validateToken(token: string): Promise<boolean>
  resetPassword(email: string): Promise<void>
  changePassword(oldPassword: string, newPassword: string): Promise<void>
}