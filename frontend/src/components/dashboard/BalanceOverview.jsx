
import { useState } from "react";

export default function BalanceOverview({ balance, currency = "NGN" }) {
  const [visible, setVisible] = useState(true);

  const formattedBalance = new Intl.NumberFormat("en-NG", {
    style: "currency",
    currency,
  }).format((balance?.available_balance ?? 0) / 100);

  const formattedPending = new Intl.NumberFormat("en-NG", {
    style: "currency",
    currency,
  }).format((balance?.pending_balance ?? 0) / 100);

  return (
    <section className="balance-overview">
      <div className="balance-heading">
        <div>
          <p>Total wallet balance</p>
          <h2>
            {visible ? formattedBalance : "••••••••"}
          </h2>
        </div>

        <button
          type="button"
          onClick={() => setVisible((current) => !current)}
          aria-label={visible ? "Hide balance" : "Show balance"}
        >
          {visible ? "Hide balance" : "Show balance"}
        </button>
      </div>

      <div className="balance-details">
        <div>
          <span>Available balance</span>
          <strong>
            {visible ? formattedBalance : "••••••"}
          </strong>
        </div>

        <div>
          <span>Pending balance</span>
          <strong>
            {visible ? formattedPending : "••••••"}
          </strong>
        </div>
      </div>
    </section>
  );
}
