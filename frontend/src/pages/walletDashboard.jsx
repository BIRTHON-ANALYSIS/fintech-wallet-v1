


// frontend/src/pages/WalletDashboard.jsx

import { useEffect, useState } from "react";

import walletService from "../services/walletService";

import BalanceOverview from "../components/dashboard/BalanceOverview";
import QuickActions from "../components/dashboard/QuickActions";
import QuickTransfer from "../components/dashboard/QuickTransfer";
import WalletCards from "../components/dashboard/WalletCards";

export default function WalletDashboard() {
  const [wallets, setWallets] = useState([]);
  const [balance, setBalance] = useState(null);
  const [transactions, setTransactions] = useState([]);

  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    let cancelled = false;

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

        if (cancelled) return;

        // Support either a list or a single wallet response.
        const walletList = Array.isArray(walletData)
          ? walletData
          : walletData?.wallets
            ? walletData.wallets
            : walletData
              ? [walletData]
              : [];

        // Support a response containing { balance: {...} }
        const balanceDetails =
          balanceData?.balance ?? balanceData;

        // Support paginated or unpaginated transaction responses.
        const transactionList = Array.isArray(transactionData)
          ? transactionData
          : transactionData?.results ?? [];

        setWallets(walletList);
        setBalance(balanceDetails);
        setTransactions(transactionList);
      } catch (err) {
        if (!cancelled) {
          setError(
            err.response?.data?.detail ||
            "Unable to load your dashboard. Please try again."
          );
        }
      } finally {
        if (!cancelled) {
          setLoading(false);
        }
      }
    }

    loadDashboard();

    return () => {
      cancelled = true;
    };
  }, []);

  if (loading) {
    return (
      <main className="dashboard-loading">
        <p>Loading your dashboard...</p>
      </main>
    );
  }

  if (error) {
    return (
      <main className="dashboard-error">
        <p role="alert">{error}</p>
        <button
          type="button"
          onClick={() => window.location.reload()}
        >
          Reload dashboard
        </button>
      </main>
    );
  }

  const primaryWallet = wallets[0];
  const currency = primaryWallet?.currency || "NGN";

  return (
    <main className="wallet-dashboard">

      {/* Wallet balance and visibility control */}
      <BalanceOverview
        balance={balance}
        currency={currency}
      />

      {/* Deposit, transfer, withdrawal and exchange shortcuts */}
      <QuickActions />

      {/* Quick wallet-to-wallet transfer form */}
      <QuickTransfer />

      {/* Customer's individual currency wallets */}
      <WalletCards wallets={wallets} />

      {/* Transactions are loaded here for the upcoming
          RecentTransactions dashboard component. */}
    </main>
  );
}