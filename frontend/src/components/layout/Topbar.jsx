
import { useSelector } from "react-redux";

export default function Topbar() {
  const user = useSelector((state) => state.auth.user);

  const firstName =
    user?.first_name ||
    user?.username ||
    "User";

  return (
    <header className="dashboard-topbar">
      <div>
        <h2>Welcome back, {firstName}</h2>
        <p>Your financial overview at a glance.</p>
      </div>

      <div className="topbar-actions">
        <button type="button" aria-label="Notifications">
          🔔
        </button>

        <button type="button" aria-label="Profile">
          👤
        </button>
      </div>
    </header>
  );
}
