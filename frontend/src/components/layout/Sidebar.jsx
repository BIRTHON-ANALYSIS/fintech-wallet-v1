import { NavLink } from "react-router-dom";

const navigation = [
  { name: "Dashboard", path: "/dashboard" },
  { name: "My Wallet", path: "/wallet" },
  { name: "Transactions", path: "/transactions" },
  { name: "Transfers", path: "/transfers" },
  { name: "Settings", path: "/settings" },
];

function Sidebar({ onNavigate }) {
  return (
    <aside className="w-64 shrink-0 min-h-screen bg-slate-950 text-white p-6">
      <h1 className="text-2xl font-bold mb-10">
        Fintech<span className="text-blue-400">Wallet</span>
      </h1>

      <nav className="space-y-2">
        {navigation.map((item) => (
          <NavLink
            key={item.path}
            to={item.path}
            onClick={onNavigate}
            className={({ isActive }) =>
              `block rounded-lg px-4 py-3 transition ${
                isActive
                  ? "bg-blue-600 text-white"
                  : "text-slate-400 hover:bg-slate-800 hover:text-white"
              }`
            }
          >
            {item.name}
          </NavLink>
        ))}
      </nav>
    </aside>
  );
}

export default Sidebar;