import api from "./api";

const walletService = {
  getWallet: async () => {
    const response = await api.get("/wallet/");
    return response.data;
  },

  getBalance: async () => {
    const response = await api.get("/wallet/balance/");
    return response.data;
  },

  getTransactions: async (params = {}) => {
    const response = await api.get("/transactions/", {
      params,
    });
    return response.data;
  },
};

export default walletService;