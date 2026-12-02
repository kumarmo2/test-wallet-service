import { useState } from 'react';
import AccountSelect from './AccountSelect.jsx';
import RupeeAmount, { amountHint, serializeRupeeAmount } from './RupeeAmount.jsx';
import { readBalanceResponse } from './balanceResponse.js';

export default function DepositForm({ accountList }) {
  const [submitting, setSubmitting] = useState(false);
  const [message, setMessage] = useState('');

  async function handleSubmit(event) {
    event.preventDefault();
    if (submitting) return;

    const form = event.currentTarget;
    const accountId = form.elements.namedItem('accountId').value;
    const amountInput = form.elements.namedItem('amount');
    if (!accountId) return;
    const amount = serializeRupeeAmount(amountInput.value);
    if (amount === null) {
      setMessage(amountHint);
      return;
    }

    setSubmitting(true);
    setMessage('');
    try {
      const response = await fetch(`/api/accounts/${encodeURIComponent(accountId)}/deposits`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: `{"amount":${amount}}`,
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
      <RupeeAmount readOnly={submitting} />
      <button type="submit" disabled={submitting || !accountList.accounts.length}>
        {submitting ? 'Depositing…' : 'Deposit'}
      </button>
      <div role="status">{message}</div>
    </form>
  );
}
