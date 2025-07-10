import React, { useState } from 'react';
import './App.css';
const API_BASE_URL = 'http://localhost:9080/api'; // Through APISIX with CORS support

interface ApiResponse {
  message?: string;
  error?: string;
  [key: string]: any;
}

const App: React.FC = () => {
  const [responses, setResponses] = useState<Record<string, ApiResponse>>({});
  const [loading, setLoading] = useState<Record<string, boolean>>({});

  const makeApiCall = async (endpoint: string, method: string = 'GET', body?: any) => {
    setLoading(prev => ({ ...prev, [endpoint]: true }));
    try {
      const response = await fetch(`${API_BASE_URL}${endpoint}`, {
        method,
        headers: {
          'Content-Type': 'application/json',
        },
        credentials: 'include', // Include cookies for authentication
        body: body ? JSON.stringify(body) : undefined,
      });

      // Check for authentication required
      if (response.status === 401 || response.status === 302 || response.redirected) {
        // Redirect to login - APISIX will handle the auth flow and redirect back
        window.location.href = 'http://localhost:9080/api/ping';
        return;
      }

      const data = await response.json();
      setResponses(prev => ({ ...prev, [endpoint]: data }));
    } catch (error: any) {
      setResponses(prev => ({
        ...prev,
        [endpoint]: { error: error.message || 'Network error' }
      }));
    } finally {
      setLoading(prev => ({ ...prev, [endpoint]: false }));
    }
  };

  const testEndpoints = [
    {
      name: 'Ping (Public)',
      endpoint: '/ping',
      method: 'GET',
    },
    {
      name: 'View File: project-readme',
      endpoint: '/files/project-readme',
      method: 'GET',
    },
    {
      name: 'View File: secret-config',
      endpoint: '/files/secret-config',
      method: 'GET',
    },
    {
      name: 'View Group: developers',
      endpoint: '/groups/developers',
      method: 'GET',
    },
    {
      name: 'View Organization: acme-corp',
      endpoint: '/organizations/acme-corp',
      method: 'GET',
    },
    {
      name: 'Check Permission: files/project-readme/viewers',
      endpoint: '/permissions/check',
      method: 'POST',
      body: { namespace: 'files', object: 'project-readme', relation: 'viewers' },
    },
  ];

  return (
    <div style={{ padding: '20px', maxWidth: '1200px', margin: '0 auto' }}>
      <h1>Direct API Testing Dashboard</h1>
      <p>Test the API endpoints directly without OIDC authentication flow.</p>

      <div style={{
        marginBottom: '30px',
        padding: '20px',
        backgroundColor: '#f8f9fa',
        borderRadius: '8px'
      }}>
        <div style={{ marginBottom: '15px' }}>
          <button
            onClick={() => window.location.href = 'http://localhost:9080/api/auth-check'}
            style={{
              padding: '10px 20px',
              backgroundColor: '#28a745',
              color: 'white',
              border: 'none',
              borderRadius: '5px',
              cursor: 'pointer',
              marginRight: '10px'
            }}
          >
            🔐 Login via APISIX
          </button>
          <button
            onClick={() => window.location.href = 'http://localhost:9080/logout'}
            style={{
              padding: '10px 20px',
              backgroundColor: '#dc3545',
              color: 'white',
              border: 'none',
              borderRadius: '5px',
              cursor: 'pointer'
            }}
          >
            🚪 Logout
          </button>
        </div>
        <p style={{ marginTop: '10px', fontSize: '14px', color: '#666' }}>
          Click "🔐 Login via APISIX" to authenticate with secure cookies, then test the API endpoints.
          <br />
          After login, your user identity will be automatically included in API requests via APISIX headers.
        </p>
      </div>

      <div style={{
        display: 'grid',
        gridTemplateColumns: 'repeat(auto-fit, minmax(300px, 1fr))',
        gap: '20px'
      }}>
        {testEndpoints.map(({ name, endpoint, method, body }) => (
          <div
            key={endpoint + method}
            style={{
              border: '1px solid #ddd',
              borderRadius: '8px',
              padding: '15px',
              backgroundColor: 'white'
            }}
          >
            <h3 style={{ marginTop: 0 }}>{name}</h3>
            <p style={{ fontSize: '12px', color: '#666' }}>
              {method} {endpoint}
            </p>
            <button
              onClick={() => makeApiCall(endpoint, method, body)}
              disabled={loading[endpoint]}
              style={{
                padding: '8px 16px',
                backgroundColor: loading[endpoint] ? '#6c757d' : '#007bff',
                color: 'white',
                border: 'none',
                borderRadius: '4px',
                cursor: loading[endpoint] ? 'not-allowed' : 'pointer',
                marginBottom: '10px'
              }}
            >
              {loading[endpoint] ? 'Loading...' : 'Test'}
            </button>

            {responses[endpoint] && (
              <div style={{
                marginTop: '10px',
                padding: '10px',
                backgroundColor: responses[endpoint].error ? '#ffe6e6' : '#e6f3ff',
                borderRadius: '4px',
                fontSize: '12px'
              }}>
                <strong>Response:</strong>
                <pre style={{ margin: '5px 0 0 0', whiteSpace: 'pre-wrap' }}>
                  {JSON.stringify(responses[endpoint], null, 2)}
                </pre>
              </div>
            )}
          </div>
        ))}
      </div>

      <div style={{
        marginTop: '40px',
        padding: '20px',
        backgroundColor: '#f8f9fa',
        borderRadius: '8px'
      }}>
        <h3>How Cookie Authentication Works</h3>
        <ol>
          <li><strong>Click Login</strong> → Redirects to APISIX → Kratos/Hydra login flow</li>
          <li><strong>After successful login</strong> → Secure httpOnly cookie is set</li>
          <li><strong>API calls</strong> → Cookie automatically included, APISIX adds user headers</li>
          <li><strong>Echo service</strong> → Receives user identity from APISIX headers</li>
          <li><strong>Keto authorization</strong> → Checks permissions based on user ID</li>
        </ol>
        <p><strong>Security Benefits:</strong> Cookies are httpOnly (XSS protection) and handled automatically by the browser.</p>
      </div>
    </div>
  );
};

export default App;