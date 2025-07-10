import axios from 'axios';

const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:9080';

export const apiClient = axios.create({
  baseURL: `${API_BASE_URL}/api`,
  headers: {
    'Content-Type': 'application/json',
  },
});

// Request interceptor to add auth token
apiClient.interceptors.request.use(
  (config) => {
    const token = localStorage.getItem('oidc.access_token');
    if (token) {
      config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
  },
  (error) => {
    return Promise.reject(error);
  }
);

// Response interceptor to handle auth errors
apiClient.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response?.status === 401) {
      // Handle unauthorized - redirect to login
      window.location.href = '/login';
    }
    return Promise.reject(error);
  }
);

// API endpoints
export const api = {
  // Public endpoints
  ping: () => apiClient.get('/ping'),
  echo: (data: any) => apiClient.post('/echo', data),

  // Protected file endpoints
  files: {
    get: (id: string) => apiClient.get(`/files/${id}`),
    update: (id: string, data: any) => apiClient.put(`/files/${id}`, data),
    delete: (id: string) => apiClient.delete(`/files/${id}`),
  },

  // Protected group endpoints
  groups: {
    get: (id: string) => apiClient.get(`/groups/${id}`),
    addMember: (id: string, member: any) => apiClient.post(`/groups/${id}/members`, member),
  },

  // Protected organization endpoints
  organizations: {
    get: (id: string) => apiClient.get(`/organizations/${id}`),
  },

  // Permission management
  permissions: {
    check: (namespace: string, object: string, relation: string) =>
      apiClient.post('/permissions/check', { namespace, object, relation }),
  },
};