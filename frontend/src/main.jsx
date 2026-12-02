import { useEffect, useState } from 'react';
import { createRoot } from 'react-dom/client';
import CreateAccountForm from './CreateAccountForm.jsx';
import './styles.css';

async function fetchAccounts(signal) {
  const response = await fetch('/api/accounts', { signal, cache: 'no-store' });
  const body = await response.json().catch(() => null);
  if (!response.ok) {
    throw new Error(body?.err || `Could not load accounts (HTTP ${response.status}).`);
  }
  if (!Array.isArray(body?.ok)) {
    throw new Error('The service returned an invalid account list.');
  }
  return body.ok;
}

function AccountSelect({ name, accountList }) {
  const { accounts, loading, error } = accountList;
  let placeholder = 'Select an account';
  if (!accounts.length) {
    if (loading) placeholder = 'Loading accounts…';
    else if (error) placeholder = 'Account list unavailable';
    else placeholder = 'No accounts yet';
  }

  return (
    <select name={name} defaultValue="" required disabled={!accounts.length}>
      <option value="">{placeholder}</option>
      {accounts.map(({ accountId, name }) => (
        <option key={accountId} value={accountId}>{name}</option>
      ))}
    </select>
  );
}

function App() {
  const [accountList, setAccountList] = useState({ accounts: [], loading: true, error: '' });
  const [listVersion, setListVersion] = useState(0);

  useEffect(() => {
    const controller = new AbortController();
    setAccountList((current) => ({ ...current, loading: true, error: '' }));

    fetchAccounts(controller.signal)
      .then((accounts) => {
        if (!controller.signal.aborted) {
          setAccountList({ accounts, loading: false, error: '' });
        }
      })
      .catch((error) => {
        if (!controller.signal.aborted) {
          setAccountList((current) => ({ ...current, loading: false, error: error.message }));
        }
      });

    return () => controller.abort();
  }, [listVersion]);

  return (
    <main>
      <header>
        <h1>Wallet service</h1>
        <p>Deposit, transfer, and balance lookup are not connected yet.</p>
        <div role="status">{accountList.error}</div>
      </header>

      <CreateAccountForm onCreated={() => setListVersion((version) => version + 1)} />

      <form aria-labelledby="deposit-heading">
        <h2 id="deposit-heading">Deposit</h2>
        <label>
          Account
          <AccountSelect name="accountId" accountList={accountList} />
        </label>
        <label>
          Amount
          <input name="amount" type="number" min="1" step="1" required />
        </label>
        <button type="submit" disabled>Deposit</button>
      </form>

      <form aria-labelledby="transfer-heading">
        <h2 id="transfer-heading">Transfer</h2>
        <label>
          From account
          <AccountSelect name="fromAccountId" accountList={accountList} />
        </label>
        <label>
          To account
          <AccountSelect name="toAccountId" accountList={accountList} />
        </label>
        <label>
          Amount
          <input name="amount" type="number" min="1" step="1" required />
        </label>
        <button type="submit" disabled>Transfer</button>
      </form>

      <form aria-labelledby="balance-heading">
        <h2 id="balance-heading">Check balance</h2>
        <label>
          Account ID
          <input name="accountId" required />
        </label>
        <button type="submit" disabled>Check balance</button>
      </form>
    </main>
  );
}

createRoot(document.getElementById('root')).render(<App />);
