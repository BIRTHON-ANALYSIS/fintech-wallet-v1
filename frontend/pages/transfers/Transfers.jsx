function Transfers() {
  return (
    <div className="max-w-2xl space-y-6">
      <div>
        <h1 className="text-2xl font-bold">Transfers</h1>
        <p className="text-slate-500">
          Send money from your wallet.
        </p>
      </div>

      <form className="bg-white border rounded-xl p-6 space-y-5">
        <div>
          <label className="block text-sm font-medium mb-2">
            Recipient wallet ID
          </label>
          <input
            type="text"
            placeholder="Enter recipient wallet ID"
            className="w-full border rounded-lg p-3 outline-none focus:ring-2 focus:ring-blue-500"
          />
        </div>

        <div>
          <label className="block text-sm font-medium mb-2">
            Amount (NGN)
          </label>
          <input
            type="number"
            min="0.01"
            step="0.01"
            placeholder="Enter amount"
            className="w-full border rounded-lg p-3 outline-none focus:ring-2 focus:ring-blue-500"
          />
        </div>

        <div>
          <label className="block text-sm font-medium mb-2">
            Description
          </label>
          <textarea
            placeholder="Optional transfer description"
            rows="3"
            className="w-full border rounded-lg p-3 outline-none focus:ring-2 focus:ring-blue-500"
          />
        </div>

        <button
          type="button"
          className="w-full bg-blue-600 text-white rounded-lg py-3 font-semibold"
        >
          Continue
        </button>
      </form>
    </div>
  );
}

export default Transfers;