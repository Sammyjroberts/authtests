import React, { createContext, useContext, useEffect, useState } from 'react';
import { AuthProvider, useAuth as useOidcAuth } from 'react-oidc-context';

interface AuthContextType {
  user: any | null;
  isAuthenticated: boolean;
  isLoading: boolean;
  login: () => void;
  logout: () => void;
  getAccessToken: () => string | null;
}

const AuthContext = createContext<AuthContextType | undefined>(undefined);

const oidcConfig = {
  authority: import.meta.env.VITE_OIDC_AUTHORITY || 'http://localhost:4444',
  client_id: import.meta.env.VITE_OIDC_CLIENT_ID || 'demo-app',
  redirect_uri: import.meta.env.VITE_OIDC_REDIRECT_URI || 'http://localhost:5173/auth/callback',
  post_logout_redirect_uri: import.meta.env.VITE_OIDC_POST_LOGOUT_REDIRECT_URI || 'http://localhost:5173',
  scope: import.meta.env.VITE_OIDC_SCOPE || 'openid email profile',
  response_type: 'code',
  automaticSilentRenew: true,
  loadUserInfo: true,
};

const AuthContextProvider: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const auth = useOidcAuth();
  const [isLoading, setIsLoading] = useState(true);

  useEffect(() => {
    // Store access token in localStorage for API client
    if (auth.user?.access_token) {
      localStorage.setItem('oidc.access_token', auth.user.access_token);
    } else {
      localStorage.removeItem('oidc.access_token');
    }
    setIsLoading(auth.isLoading);
  }, [auth.user, auth.isLoading]);

  const login = () => {
    auth.signinRedirect();
  };

  const logout = () => {
    localStorage.removeItem('oidc.access_token');
    auth.signoutRedirect();
  };

  const getAccessToken = () => {
    return auth.user?.access_token || null;
  };

  const contextValue: AuthContextType = {
    user: auth.user,
    isAuthenticated: !!auth.user && !auth.user.expired,
    isLoading,
    login,
    logout,
    getAccessToken,
  };

  return <AuthContext.Provider value={contextValue}>{children}</AuthContext.Provider>;
};

export const useAuth = (): AuthContextType => {
  const context = useContext(AuthContext);
  if (!context) {
    throw new Error('useAuth must be used within an AuthProvider');
  }
  return context;
};

export const AppAuthProvider: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  return (
    <AuthProvider {...oidcConfig}>
      <AuthContextProvider>{children}</AuthContextProvider>
    </AuthProvider>
  );
};