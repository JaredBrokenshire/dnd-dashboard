import axios from 'axios';

const api = axios.create({
  baseURL: process.env.VUE_APP_API_BASE_URL || 'http://api.dnd-dashboard.com:8080',
  headers: {
    'Content-Type': 'application/json',
  },
  withCredentials: true
});

export default api;