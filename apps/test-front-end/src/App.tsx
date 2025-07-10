import React from 'react';
import { BrowserRouter as Router, Routes, Route, Link } from 'react-router-dom';
import { AppAuthProvider, useAuth } from './contexts/AuthContext';
import ProtectedRoute from './components/ProtectedRoute';
import Dashboard from './components/Dashboard';
import AuthCallback from './components/AuthCallback';
import './App.css';

const HomePage: React.FC = () => {
  const { isAuthenticated, login, user } = useAuth();

  return (
    <div style={{ 
      padding: '40px', 
      textAlign: 'center',
      maxWidth: '800px',
      margin: '0 auto'
    }}>
      <h1>Authentication Test Application</h1>
      <p>This application demonstrates APISIX OIDC integration with Keto authorization.</p>
      
      {isAuthenticated ? (
        <div style={{ marginTop: '30px' }}>
          <h2>Welcome back, {user?.profile?.email || 'User'}!</h2>
          <p>You are successfully authenticated.</p>
          <Link 
            to="/dashboard"
            style={{
              display: 'inline-block',
              padding: '12px 24px',
              backgroundColor: '#007bff',
              color: 'white',
              textDecoration: 'none',
              borderRadius: '5px',
              margin: '10px'
            }}
          >
            Go to Dashboard
          </Link>
        </div>
      ) : (
        <div style={{ marginTop: '30px' }}>
          <h2>Get Started</h2>
          <p>Sign in to test the protected API endpoints and authorization features.</p>
          <button
            onClick={login}
            style={{
              padding: '12px 24px',
              fontSize: '16px',
              backgroundColor: '#28a745',
              color: 'white',
              border: 'none',
              borderRadius: '5px',
              cursor: 'pointer',
              margin: '10px'
            }}
          >
            Sign In
          </button>
        </div>
      )}

      <div style={{ 
        marginTop: '40px',
        padding: '20px',
        backgroundColor: '#f8f9fa',
        borderRadius: '8px',
        textAlign: 'left'
      }}>
        <h3>Features:</h3>
        <ul>
          <li>🔐 OIDC authentication via Hydra</li>
          <li>🛡️ APISIX gateway with OpenID Connect plugin</li>
          <li>🎯 Keto-based authorization (RBAC/ReBAC)</li>
          <li>📊 Real-time permission testing</li>
          <li>🔧 User ID-based permissions (not email)</li>
        </ul>
      </div>
    </div>
  );
};

const AppContent: React.FC = () => {
  return (
    <Router>
      <Routes>
        <Route path="/" element={<HomePage />} />
        <Route path="/auth/callback" element={<AuthCallback />} />
        <Route 
          path="/dashboard" 
          element={
            <ProtectedRoute>
              <Dashboard />
            </ProtectedRoute>
          } 
        />
      </Routes>
    </Router>
  );
};

const App: React.FC = () => {
  return (
    <AppAuthProvider>
      <AppContent />
    </AppAuthProvider>
  );
};

export default App;
