import { useState } from 'react';
import AccountSelect from './AccountSelect.jsx';
import RupeeAmount, { amountHint, serializeRupeeAmount } from './RupeeAmount.jsx';

const unconfirmed = 'Could not confirm the transfer. Check the account balances before retrying.';

export default function TransferForm({ accountList }) {
  const [submitting, setSubmitting] = useState(false);
  const [message, setMessage] = useState('');
  const hasEnoughAccounts = accountList.accounts.length >= 2;

  async function handleSubmit(event) {
    event.preventDefault();
    if (submitting || !hasEnoughAccounts) return;

    const { elements } = event.currentTarget;
    const fromAccountId = elements.namedItem('fromAccountId').value;
    const toAccountId = elements.namedItem('toAccountId').value;
    const amountInput = elements.namedItem('amount');

    if (!fromAccountId || !toAccountId) return;
    if (fromAccountId === toAccountId) {
      setMessage('Sender and recipient must be different accounts.');
      return;
    }
    const amount = serializeRupeeAmount(amountInput.value);
    if (amount === null) {
      setMessage(amountHint);
      return;
    }

    setSubmitting(true);
    setMessage('');
    try {
      const response = await fetch('/api/transfers', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: `{"fromAccountId":${JSON.stringify(fromAccountId)},"toAccountId":${JSON.stringify(toAccountId)},"amount":${amount}}`,
      });
      const body = await response.json().catch(() => null);
      if (!response.ok) {
        setMessage(body?.err || `Could not complete the transfer (HTTP ${response.status}).`);
        return;
      }

      if (typeof body?.ok !== 'string') {
        setMessage(unconfirmed);
        return;
      }
      amountInput.value = '';
      setMessage(body.ok);
    } catch {
      setMessage(unconfirmed);
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <form aria-labelledby="transfer-heading" onSubmit={handleSubmit}>
      <h2 id="transfer-heading">Transfer</h2>
      <label>
        From account
        <AccountSelect name="fromAccountId" accountList={accountList} disabled={submitting} />
      </label>
      <label>
        To account
        <AccountSelect name="toAccountId" accountList={accountList} disabled={submitting} />
      </label>
      <RupeeAmount readOnly={submitting} />
      <button type="submit" disabled={submitting || !hasEnoughAccounts}>
        {submitting ? 'Transferring…' : 'Transfer'}
      </button>
      {!hasEnoughAccounts && !accountList.loading && !accountList.error && (
        <div>At least two accounts are needed to transfer.</div>
      )}
      <div role="status">{message}</div>
    </form>
  );
}
