// User entity representing a user in our domain
export interface User {
  readonly id: string
  readonly email: string
  readonly name: string
  readonly createdAt: Date
  readonly updatedAt: Date
}

// Value object for user credentials
export interface UserCredentials {
  readonly email: string
  readonly password: string
}

// Value object for user registration data
export interface UserRegistration {
  readonly email: string
  readonly password: string
  readonly name: string
}

// Domain events (for future event-driven architecture)
export interface UserCreatedEvent {
  readonly type: 'USER_CREATED'
  readonly userId: string
  readonly timestamp: Date
}

export interface UserUpdatedEvent {
  readonly type: 'USER_UPDATED'
  readonly userId: string
  readonly timestamp: Date
}