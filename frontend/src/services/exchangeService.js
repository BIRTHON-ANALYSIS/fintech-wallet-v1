import api from "./api";

export const previewExchange = async ({
  from_currency,
  to_currency,
  amount_minor,
}) => {
  const response = await api.post(
    "/wallets/exchange/preview/",
    {
      from_currency,
      to_currency,
      amount_minor,
    }
  );

  return response.data;
};