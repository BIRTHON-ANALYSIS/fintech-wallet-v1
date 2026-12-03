function Wallet() {
  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold">My Wallet</h1>
        <p className="text-slate-500">
          Manage your wallet and available funds.
        </p>
      </div>

      <section className="bg-slate-950 text-white rounded-2xl p-8">
        <p className="text-slate-400">Available Balance</p>

        <h2 className="text-4xl font-bold mt-3">₦0.00</h2>

        <p className="text-slate-400 mt-6 text-sm">
          NGN Wallet
        </p>
      </section>

      <section className="grid grid-cols-1 md:grid-cols-2 gap-6">
        <div className="bg-white border rounded-xl p-6">
          <h3 className="font-semibold">Deposit</h3>
          <p className="text-sm text-slate-500 mt-2">
            Add funds to your wallet.
          </p>
          <button className="mt-5 bg-blue-600 text-white px-5 py-2 rounded-lg">
            Deposit funds
          </button>
        </div>

        <div className="bg-white border rounded-xl p-6">
          <h3 className="font-semibold">Withdraw</h3>
          <p className="text-sm text-slate-500 mt-2">
            Withdraw funds from your wallet.
          </p>
          <button className="mt-5 bg-slate-900 text-white px-5 py-2 rounded-lg">
            Withdraw funds
          </button>
        </div>
      </section>
    </div>
  );
}

export default Wallet;