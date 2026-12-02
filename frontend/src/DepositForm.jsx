import { useState } from 'react';
import AccountSelect from './AccountSelect.jsx';
import { readBalanceResponse } from './balanceResponse.js';

const amountPattern = '(?:[0-9]+(?:[.][0-9]{1,2})?|[.][0-9]{1,2})';
const validAmount = new RegExp(`^${amountPattern}$`);
const amountHint = 'Enter a positive amount in rupees with up to two decimal places.';

export default function DepositForm({ accountList }) {
  const [submitting, setSubmitting] = useState(false);
  const [message, setMessage] = useState('');

  async function handleSubmit(event) {
    event.preventDefault();
    if (submitting) return;

    const form = event.currentTarget;
    const accountId = form.elements.namedItem('accountId').value;
    const amountInput = form.elements.namedItem('amount');
    const amount = amountInput.value;
    if (!accountId) return;
    if (!validAmount.test(amount) || !/[1-9]/.test(amount)) {
      setMessage(amountHint);
      return;
    }

    // Normalize inputs like .50 and 001.25 into JSON numbers without rounding.
    const decimal = amount.replace(/^0+(?=[0-9])/, '').replace(/^[.]/, '0.');
    setSubmitting(true);
    setMessage('');
    try {
      const response = await fetch(`/api/accounts/${encodeURIComponent(accountId)}/deposits`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: `{"amount":${decimal}}`,
      });
      const body = await readBalanceResponse(response);
      if (!response.ok) {
        setMessage(body?.err || `Could not complete the deposit (HTTP ${response.status}).`);
        return;
      }

      amountInput.value = '';
      const balance = body?.ok?.balance;
      setMessage(typeof balance === 'string'
        ? `Deposit complete. New balance: ₹${balance}`
        : 'Deposit complete, but the new balance could not be displayed.');
    } catch {
      setMessage('Could not confirm the deposit. Check the account balance before retrying.');
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <form aria-labelledby="deposit-heading" onSubmit={handleSubmit}>
      <h2 id="deposit-heading">Deposit</h2>
      <label>
        Account
        <AccountSelect name="accountId" accountList={accountList} disabled={submitting} />
      </label>
      <label>
        Amount (₹)
        <input
          name="amount"
          inputMode="decimal"
          pattern={amountPattern}
          title={amountHint}
          required
          readOnly={submitting}
        />
      </label>
      <button type="submit" disabled={submitting || !accountList.accounts.length}>
        {submitting ? 'Depositing…' : 'Deposit'}
      </button>
      <div role="status">{message}</div>
    </form>
  );
}
