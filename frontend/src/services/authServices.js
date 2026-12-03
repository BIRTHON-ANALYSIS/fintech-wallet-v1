import api from "./api";

const AUTH_URL = "/accounts/";

const authService = {
  register: async (userData) => {
    const response = await api.post(
      `${AUTH_URL}register/`,
      userData
    );
    return response.data;
  },

  login: async (credentials) => {
    const response = await api.post(
      `${AUTH_URL}login/`,
      credentials
    );
    return response.data;
  },

  verifyEmail: async (data) => {
    const response = await api.post(
      `${AUTH_URL}verify-email/`,
      data
    );
    return response.data;
  },

  resendOTP: async (data) => {
    const response = await api.post(
      `${AUTH_URL}resend-otp/`,
      data
    );
    return response.data;
  },

  logout: async (data) => {
    const response = await api.post(
      `${AUTH_URL}logout/`,
      data
    );
    return response.data;
  },


  getProfile: async () => {
    const response = await api.get(
      `${AUTH_URL}me/`
    );
    return response.data;
  },


  refreshToken: async (refresh) => {
  const response = await api.post(
    `${AUTH_URL}token/refresh/`,
    { refresh }
  );

  return response.data;
},
};

export default authService;