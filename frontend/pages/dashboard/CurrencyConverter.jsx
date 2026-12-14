import { useState } from "react";
import { previewExchange } from "../../services/exchangeService";

const currencies = ["NGN", "USD", "EUR"];

function CurrencyConverter() {
  const [fromCurrency, setFromCurrency] = useState("USD");
  const [toCurrency, setToCurrency] = useState("NGN");
  const [amount, setAmount] = useState("100");

  const [preview, setPreview] = useState(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");

  const formatMoney = (minor, currency) => {
    return new Intl.NumberFormat("en-NG", {
      style: "currency",
      currency,
    }).format(minor / 100);
  };

  const handlePreview = async (event) => {
    event.preventDefault();

    setError("");
    setPreview(null);

    const numericAmount = Number(amount);

    if (!Number.isFinite(numericAmount) || numericAmount <= 0) {
      setError("Enter a valid amount.");
      return;
    }

    // Convert the user-entered decimal amount into integer minor units.
    const amountMinor = Math.round(numericAmount * 100);

    if (!Number.isSafeInteger(amountMinor) || amountMinor <= 0) {
      setError("The amount is outside the supported range.");
      return;
    }

    setLoading(true);

    try {
      const result = await previewExchange({
        from_currency: fromCurrency,
        to_currency: toCurrency,
        amount_minor: amountMinor,
      });

      setPreview(result);
    } catch (err) {
      setError(
        err.response?.data?.detail ||
        err.response?.data?.error ||
        "Unable to retrieve exchange preview."
      );
    } finally {
      setLoading(false);
    }
  };

  return (
    <section className="rounded-xl border p-5">
      <h2 className="text-xl font-semibold">
        Currency Converter
      </h2>

      <p className="mt-1 text-sm text-gray-500">
        Preview an estimated currency conversion.
      </p>

      <form onSubmit={handlePreview} className="mt-5 space-y-4">
        <div>
          <label className="block text-sm font-medium">
            Amount
          </label>

          <input
            type="number"
            min="0.01"
            step="0.01"
            value={amount}
            onChange={(event) => setAmount(event.target.value)}
            className="mt-1 w-full rounded-lg border p-3"
            required
          />
        </div>

        <div>
          <label className="block text-sm font-medium">
            From
          </label>

          <select
            value={fromCurrency}
            onChange={(event) => {
              setFromCurrency(event.target.value);
              setPreview(null);
            }}
            className="mt-1 w-full rounded-lg border p-3"
          >
            {currencies.map((currency) => (
              <option key={currency} value={currency}>
                {currency}
              </option>
            ))}
          </select>
        </div>

        <div>
          <label className="block text-sm font-medium">
            To
          </label>

          <select
            value={toCurrency}
            onChange={(event) => {
              setToCurrency(event.target.value);
              setPreview(null);
            }}
            className="mt-1 w-full rounded-lg border p-3"
          >
            {currencies.map((currency) => (
              <option key={currency} value={currency}>
                {currency}
              </option>
            ))}
          </select>
        </div>

        <button
          type="submit"
          disabled={loading}
          className="w-full rounded-lg bg-blue-600 p-3 text-white disabled:opacity-60"
        >
          {loading ? "Calculating..." : "Preview conversion"}
        </button>
      </form>

      {error && (
        <p className="mt-4 text-sm text-red-600">
          {error}
        </p>
      )}

      {preview && (
        <div className="mt-5 rounded-lg bg-gray-50 p-4">
          <p className="text-sm text-gray-500">
            Estimated converted amount
          </p>

          <h3 className="mt-1 text-2xl font-bold">
            {formatMoney(
              preview.to_amount_minor,
              preview.to_currency
            )}
          </h3>

          <p className="mt-3 text-sm">
            Rate: 1 {preview.from_currency} ={" "}
            {preview.rate} {preview.to_currency}
          </p>

          <p className="mt-2 text-xs text-gray-500">
            Provider: {preview.provider}
          </p>

          <p className="mt-1 text-xs text-gray-500">
            Rate expires: {new Date(preview.expires_at).toLocaleString()}
          </p>
          

          <p className="mt-3 text-xs text-gray-500">
            This is a preview only. No wallet balance has been changed.
          </p>
        </div>
      )}
    </section>
  );
}

export default CurrencyConverter;