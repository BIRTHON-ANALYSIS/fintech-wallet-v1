
import { useNavigate } from "react-router-dom";

const actions = [
  { label: "Add Money", path: "/deposit", icon: "+" },
  { label: "Transfer", path: "/transfers", icon: "⇄" },
  { label: "Withdraw", path: "/withdraw", icon: "↓" },
  { label: "Exchange", path: "/exchange", icon: "↔" },
];

export default function QuickActions() {
  const navigate = useNavigate();

  return (
    <section className="quick-actions">
      <h3>Quick Actions</h3>

      <div className="quick-actions-grid">
        {actions.map((action) => (
          <button
            key={action.path}
            type="button"
            onClick={() => navigate(action.path)}
          >
            <span>{action.icon}</span>
            {action.label}
          </button>
        ))}
      </div>
    </section>
  );
}
