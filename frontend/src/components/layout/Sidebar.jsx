
import { NavLink } from "react-router-dom";

const navigation = [
  { label: "Overview", path: "/dashboard", icon: "⌂" },
  { label: "My Wallets", path: "/wallets", icon: "▣" },
  { label: "Transfers", path: "/transfers", icon: "⇄" },
  { label: "Transactions", path: "/transactions", icon: "↕" },
  { label: "FX & Exchange", path: "/exchange", icon: "◎" },
  { label: "Notifications", path: "/notifications", icon: "♧" },
  { label: "Security & KYC", path: "/security", icon: "◇" },
  { label: "Settings", path: "/settings", icon: "⚙" },
];

export default function Sidebar() {
  return (
    <aside className="dashboard-sidebar">
      <div className="sidebar-brand">
        <h2>Fintech Wallet</h2>
      </div>

      <nav>
        {navigation.map((item) => (
          <NavLink
            key={item.path}
            to={item.path}
            end={item.path === "/dashboard"}
            className={({ isActive }) =>
              isActive ? "sidebar-link active" : "sidebar-link"
            }
          >
            <span>{item.icon}</span>
            {item.label}
          </NavLink>
        ))}
      </nav>
    </aside>
  );
}
