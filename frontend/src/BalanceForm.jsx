import { useState } from 'react';
import AccountSelect from './AccountSelect.jsx';
import { readBalanceResponse } from './balanceResponse.js';

export default function BalanceForm({ accountList }) {
  const [loading, setLoading] = useState(false);
  const [message, setMessage] = useState('');

  async function handleSubmit(event) {
    event.preventDefault();
    if (loading) return;

    const accountId = event.currentTarget.elements.namedItem('accountId').value;
    if (!accountId) return;

    setLoading(true);
    setMessage('');
    try {
      const response = await fetch(`/api/accounts/${encodeURIComponent(accountId)}/balance`, {
        cache: 'no-store',
      });
      const body = await readBalanceResponse(response);
      if (!response.ok) {
        setMessage(body?.err || `Could not load the balance (HTTP ${response.status}).`);
        return;
      }

      const balance = body?.ok?.balance;
      setMessage(typeof balance === 'string'
        ? `Balance: ₹${balance}`
        : 'The balance could not be displayed.');
    } catch {
      setMessage('Could not reach the wallet service. Try again.');
    } finally {
      setLoading(false);
    }
  }

  return (
    <form aria-labelledby="balance-heading" onSubmit={handleSubmit} onChange={() => setMessage('')}>
      <h2 id="balance-heading">Check balance</h2>
      <label>
        Account
        <AccountSelect name="accountId" accountList={accountList} disabled={loading} />
      </label>
      <button type="submit" disabled={loading || !accountList.accounts.length}>
        {loading ? 'Checking…' : 'Check balance'}
      </button>
      <div role="status">{message}</div>
    </form>
  );
}
