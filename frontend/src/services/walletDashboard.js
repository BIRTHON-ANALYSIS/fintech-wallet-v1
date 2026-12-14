
import { useEffect, useState } from "react";
import walletService from "../services/walletService";

export default function WalletDashboard() {
  const [wallet, setWallet] = useState(null);
  const [balance, setBalance] = useState(null);
  const [transactions, setTransactions] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    let active = true;

    async function loadDashboard() {
      try {
        setLoading(true);
        setError("");

        const [walletData, balanceData, transactionData] =
          await Promise.all([
            walletService.getWallet(),
            walletService.getBalance(),
            walletService.getTransactions({ limit: 5 }),
          ]);

        if (!active) return;

        setWallet(walletData);
        setBalance(balanceData);
        setTransactions(
          Array.isArray(transactionData)
            ? transactionData
            : transactionData.results ?? []
        );
      } catch (err) {
        if (active) {
          setError(
            err.response?.data?.detail ||
            "Unable to load wallet information."
          );
        }
      } finally {
        if (active) setLoading(false);
      }
    }

    loadDashboard();

    return () => {
      active = false;
    };
  }, []);

  if (loading) {
    return <p>Loading your wallet...</p>;
  }

  if (error) {
    return <p role="alert">{error}</p>;
  }

  const currency = wallet?.currency || "NGN";

  return (
    <main className="wallet-dashboard">
      <h1>My Wallet</h1>

      <section className="wallet-balance">
        <h2>Available Balance</h2>
        <p>
          {currency}{" "}
          {balance?.balance ?? wallet?.balance ?? "0"}
        </p>
      </section>

      <section>
        <h2>Recent Transactions</h2>

        {transactions.length === 0 ? (
          <p>No transactions yet.</p>
        ) : (
          <ul>
            {transactions.map((transaction) => (
              <li key={transaction.id}>
                <strong>
                  {transaction.transaction_type ||
                    transaction.type ||
                    "Transaction"}
                </strong>
                <span>
                  {transaction.amount} {currency}
                </span>
                <span>{transaction.status}</span>
              </li>
            ))}
          </ul>
        )}
      </section>
    </main>
  );
}
