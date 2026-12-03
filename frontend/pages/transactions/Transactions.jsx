const transactions = [
  {
    id: 1,
    description: "Wallet funding",
    type: "Deposit",
    amount: "+₦0.00",
    status: "Pending",
  },
  {
    id: 2,
    description: "Wallet transfer",
    type: "Transfer",
    amount: "-₦0.00",
    status: "Completed",
  },
];

function Transactions() {
  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold">Transactions</h1>
        <p className="text-slate-500">
          Review your financial activity.
        </p>
      </div>

      <div className="bg-white border rounded-xl overflow-x-auto">
        <table className="w-full text-left">
          <thead className="bg-slate-50 text-slate-500 text-sm">
            <tr>
              <th className="p-4">Description</th>
              <th className="p-4">Type</th>
              <th className="p-4">Amount</th>
              <th className="p-4">Status</th>
            </tr>
          </thead>

          <tbody>
            {transactions.map((transaction) => (
              <tr key={transaction.id} className="border-t">
                <td className="p-4">{transaction.description}</td>
                <td className="p-4">{transaction.type}</td>
                <td className="p-4 font-semibold">
                  {transaction.amount}
                </td>
                <td className="p-4">{transaction.status}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}

export default Transactions;