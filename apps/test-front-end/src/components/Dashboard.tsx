import React, { useState } from 'react';
import { useAuth } from '../contexts/AuthContext';
import { api } from '../services/api';

interface ApiResponse {
  message?: string;
  error?: string;
  [key: string]: any;
}

const Dashboard: React.FC = () => {
  const { user, logout } = useAuth();
  const [responses, setResponses] = useState<Record<string, ApiResponse>>({});
  const [loading, setLoading] = useState<Record<string, boolean>>({});

  const makeApiCall = async (endpoint: string, apiCall: () => Promise<any>) => {
    setLoading(prev => ({ ...prev, [endpoint]: true }));
    try {
      const response = await apiCall();
      setResponses(prev => ({ ...prev, [endpoint]: response.data }));
    } catch (error: any) {
      setResponses(prev => ({ 
        ...prev, 
        [endpoint]: { 
          error: error.response?.data?.error || error.message || 'Unknown error' 
        } 
      }));
    } finally {
      setLoading(prev => ({ ...prev, [endpoint]: false }));
    }
  };

  const testEndpoints = [
    {
      name: 'Ping (Public)',
      endpoint: 'ping',
      call: () => api.ping(),
    },
    {
      name: 'View File: project-readme',
      endpoint: 'files-project-readme',
      call: () => api.files.get('project-readme'),
    },
    {
      name: 'View File: secret-config',
      endpoint: 'files-secret-config',
      call: () => api.files.get('secret-config'),
    },
    {
      name: 'View Group: developers',
      endpoint: 'groups-developers',
      call: () => api.groups.get('developers'),
    },
    {
      name: 'View Organization: acme-corp',
      endpoint: 'organizations-acme-corp',
      call: () => api.organizations.get('acme-corp'),
    },
    {
      name: 'Check Permission: files/project-readme/viewers',
      endpoint: 'permission-check',
      call: () => api.permissions.check('files', 'project-readme', 'viewers'),
    },
  ];

  return (
    <div style={{ padding: '20px', maxWidth: '1200px', margin: '0 auto' }}>
      <header style={{ 
        display: 'flex', 
        justifyContent: 'space-between', 
        alignItems: 'center',
        marginBottom: '30px',
        padding: '20px',
        backgroundColor: '#f8f9fa',
        borderRadius: '8px'
      }}>
        <div>
          <h1>Authentication Dashboard</h1>
          <p>Welcome, {user?.profile?.email || user?.profile?.name || 'User'}!</p>
          <small>User ID: {user?.profile?.sub}</small>
        </div>
        <button 
          onClick={logout}
          style={{
            padding: '10px 20px',
            backgroundColor: '#dc3545',
            color: 'white',
            border: 'none',
            borderRadius: '5px',
            cursor: 'pointer'
          }}
        >
          Logout
        </button>
      </header>

      <div style={{ marginBottom: '30px' }}>
        <h2>User Information</h2>
        <pre style={{ 
          backgroundColor: '#f8f9fa', 
          padding: '15px', 
          borderRadius: '5px',
          overflow: 'auto',
          fontSize: '12px'
        }}>
          {JSON.stringify(user?.profile, null, 2)}
        </pre>
      </div>

      <div>
        <h2>API Test Dashboard</h2>
        <p>Test various protected and public endpoints to verify authorization is working:</p>
        
        <div style={{ 
          display: 'grid', 
          gridTemplateColumns: 'repeat(auto-fit, minmax(300px, 1fr))',
          gap: '20px',
          marginTop: '20px'
        }}>
          {testEndpoints.map(({ name, endpoint, call }) => (
            <div 
              key={endpoint}
              style={{
                border: '1px solid #ddd',
                borderRadius: '8px',
                padding: '15px',
                backgroundColor: 'white'
              }}
            >
              <h3 style={{ marginTop: 0 }}>{name}</h3>
              <button
                onClick={() => makeApiCall(endpoint, call)}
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
      </div>
    </div>
  );
};

export default Dashboard;