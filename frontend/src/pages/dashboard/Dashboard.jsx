


const summaryCards = [
  {
    title: "Total Balance",
    amount: "₦0.00",
    description: "Available wallet balance",
  },
  {
    title: "Total Deposits",
    amount: "₦0.00",
    description: "All-time deposits",
  },
  {
    title: "Total Transfers",
    amount: "₦0.00",
    description: "All-time transfers",
  },
];

function Dashboard() {
  return (
    <div className="space-y-8">
      <section>
        <h1 className="text-2xl font-bold">Overview</h1>
        <p className="text-slate-500 mt-1">
          Monitor your wallet activity and finances.
        </p>
      </section>

      <section className="grid grid-cols-1 md:grid-cols-3 gap-6">
        {summaryCards.map((card) => (
          <div
            key={card.title}
            className="bg-white border border-slate-200 rounded-xl p-6 shadow-sm"
          >
            <p className="text-sm text-slate-500">{card.title}</p>

            <h2 className="text-2xl font-bold mt-3">
              {card.amount}
            </h2>

            <p className="text-xs text-slate-400 mt-2">
              {card.description}
            </p>
          </div>
        ))}
      </section>

      <section className="bg-white border border-slate-200 rounded-xl p-6">
        <h2 className="text-lg font-semibold">Recent Transactions</h2>

        <p className="text-sm text-slate-500 mt-4">
          Your recent wallet transactions will appear here.
        </p>
      </section>
    </div>
  );
}

export default Dashboard;