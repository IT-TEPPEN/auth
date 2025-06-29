import { useEffect, useState } from 'react'

interface HealthStatus {
  status: string
  service: string
}

export function DashboardPage() {
  const [health, setHealth] = useState<HealthStatus | null>(null)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    fetch('/api/health')
      .then(res => res.json())
      .then(data => {
        setHealth(data)
        setLoading(false)
      })
      .catch(err => {
        console.error('Failed to fetch health status:', err)
        setLoading(false)
      })
  }, [])

  return (
    <div className="px-4 py-6 sm:px-0">
      <div className="border-4 border-dashed border-gray-200 rounded-lg h-96 p-8">
        <div className="text-center">
          <h1 className="text-4xl font-bold text-gray-900 mb-8">
            OIDC Authentication Server
          </h1>
          
          <div className="mb-8">
            <h2 className="text-2xl font-semibold text-gray-700 mb-4">
              Server Status
            </h2>
            {loading ? (
              <p className="text-gray-500">Loading...</p>
            ) : health ? (
              <div className="bg-green-100 border border-green-400 text-green-700 px-4 py-3 rounded">
                <p>Status: {health.status}</p>
                <p>Service: {health.service}</p>
              </div>
            ) : (
              <div className="bg-red-100 border border-red-400 text-red-700 px-4 py-3 rounded">
                <p>Failed to connect to server</p>
              </div>
            )}
          </div>

          <div className="space-y-4">
            <div className="bg-blue-50 border border-blue-200 rounded-lg p-6">
              <h3 className="text-lg font-medium text-blue-900 mb-2">
                OIDC Endpoints
              </h3>
              <div className="text-sm text-blue-700 space-y-1">
                <p>Authorization: <code>/api/v1/auth</code></p>
                <p>Token: <code>/api/v1/token</code></p>
                <p>UserInfo: <code>/api/v1/userinfo</code></p>
                <p>Discovery: <code>/.well-known/openid-configuration</code></p>
                <p>JWKS: <code>/.well-known/jwks.json</code></p>
              </div>
            </div>

            <div className="bg-gray-50 border border-gray-200 rounded-lg p-6">
              <h3 className="text-lg font-medium text-gray-900 mb-2">
                Development Features
              </h3>
              <div className="text-sm text-gray-700 space-y-1">
                <p>✅ Go backend with Gin framework</p>
                <p>✅ React frontend with Vite</p>
                <p>✅ PostgreSQL database</p>
                <p>✅ Docker devcontainer setup</p>
                <p>🚧 OIDC authentication flow (TODO)</p>
                <p>🚧 JWT token handling (TODO)</p>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}