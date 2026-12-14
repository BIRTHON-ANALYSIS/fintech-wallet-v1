
import { useState } from "react";

const currencyDetails = {
  NGN: { name: "Nigerian Naira", symbol: "₦", flag: "🇳🇬" },
  USD: { name: "US Dollar", symbol: "$", flag: "🇺🇸" },
  GBP: { name: "British Pound", symbol: "£", flag: "🇬🇧" },
  EUR: { name: "Euro", symbol: "€", flag: "🇪🇺" },
};

function formatMinorUnits(amount, currency) {
  return new Intl.NumberFormat("en", {
    style: "currency",
    currency,
  }).format((amount ?? 0) / 100);
}

export default function WalletCards({ wallets = [] }) {
  const [visible, setVisible] = useState(true);

  return (
    <section className="wallet-cards-section">
      <div className="section-heading">
        <div>
          <h3>My Wallets</h3>
          <p>Manage your currency accounts.</p>
        </div>

        <button
          type="button"
          onClick={() => setVisible((current) => !current)}
        >
          {visible ? "Hide balances" : "Show balances"}
        </button>
      </div>

      <div className="wallet-cards-grid">
        {wallets.map((wallet) => {
          const currency = wallet.currency;
          const details = currencyDetails[currency];

          if (!details) return null;

          return (
            <article className="wallet-card" key={wallet.id}>
              <div className="wallet-card-heading">
                <span>{details.flag}</span>
                <span>{currency}</span>
              </div>

              <p>{details.name}</p>

              <h2>
                {visible
                  ? formatMinorUnits(
                      wallet.available_balance,
                      currency
                    )
                  : "••••••••"}
              </h2>

              <p>
                Pending:{" "}
                {visible
                  ? formatMinorUnits(
                      wallet.pending_balance,
                      currency
                    )
                  : "••••"}
              </p>

              <span className="wallet-status">
                {wallet.status}
              </span>
            </article>
          );
        })}
      </div>

      {wallets.length === 0 && (
        <p>No wallets available yet.</p>
      )}
    </section>
  );
}
