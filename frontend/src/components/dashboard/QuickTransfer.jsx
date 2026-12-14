
import { useState } from "react";

export default function QuickTransfer() {
  const [recipient, setRecipient] = useState("");
  const [amount, setAmount] = useState("");
  const [description, setDescription] = useState("");

  function handleReview(event) {
    event.preventDefault();

    if (!recipient.trim()) {
      alert("Enter the recipient wallet ID.");
      return;
    }

    if (!amount || Number(amount) <= 0) {
      alert("Enter a valid transfer amount.");
      return;
    }

    // Next step: open transaction review.
    console.log({
      recipient,
      amount,
      description,
    });
  }

  return (
    <section className="quick-transfer">
      <h3>Quick Transfer</h3>
      <p>Send money to another wallet.</p>

      <form onSubmit={handleReview}>
        <label>Recipient Wallet ID</label>
        <input
          value={recipient}
          onChange={(e) => setRecipient(e.target.value)}
          placeholder="Enter wallet ID"
          required
        />

        <label>Amount (NGN)</label>
        <input
          type="number"
          min="0.01"
          step="0.01"
          value={amount}
          onChange={(e) => setAmount(e.target.value)}
          placeholder="0.00"
          required
        />

        <label>Description (optional)</label>
        <input
          value={description}
          onChange={(e) => setDescription(e.target.value)}
          placeholder="What is this transfer for?"
        />

        <button type="submit">
          Review Transfer
        </button>
      </form>
    </section>
  );
}
