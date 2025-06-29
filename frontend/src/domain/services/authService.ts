import type { UserCredentials, UserRegistration, User } from '../entities'
import type { AuthRepository } from '../repositories'

// Domain service for authentication business logic
export class AuthService {
  private authRepository: AuthRepository

  constructor(authRepository: AuthRepository) {
    this.authRepository = authRepository
  }

  async login(credentials: UserCredentials): Promise<{ user: User; token: string }> {
    // Domain validation
    this.validateCredentials(credentials)
    
    try {
      const result = await this.authRepository.login(credentials)
      return result
    } catch (error) {
      throw new Error('Login failed: Invalid credentials')
    }
  }

  async logout(): Promise<void> {
    await this.authRepository.logout()
  }

  async register(userData: UserRegistration): Promise<User> {
    // Domain validation
    this.validateRegistrationData(userData)
    
    // Business rule: Check if user already exists would be handled by repository
    // but we can add domain-specific validations here
    
    // For demo purposes, we'll just validate and delegate to repository
    // In a real implementation, this might involve multiple steps
    throw new Error('Registration not implemented - this is a sample service')
  }

  private validateCredentials(credentials: UserCredentials): void {
    if (!credentials.email || !credentials.password) {
      throw new Error('Email and password are required')
    }
    
    if (!this.isValidEmail(credentials.email)) {
      throw new Error('Invalid email format')
    }
    
    if (credentials.password.length < 8) {
      throw new Error('Password must be at least 8 characters long')
    }
  }

  private validateRegistrationData(userData: UserRegistration): void {
    this.validateCredentials(userData)
    
    if (!userData.name || userData.name.trim().length === 0) {
      throw new Error('Name is required')
    }
    
    if (userData.name.length > 100) {
      throw new Error('Name must be less than 100 characters')
    }
  }

  private isValidEmail(email: string): boolean {
    const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/
    return emailRegex.test(email)
  }
}