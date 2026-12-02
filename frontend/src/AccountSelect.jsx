export default function AccountSelect({ name, accountList, disabled = false }) {
  const { accounts, loading, error } = accountList;
  let placeholder = 'Select an account';
  if (!accounts.length) {
    if (loading) placeholder = 'Loading accounts…';
    else if (error) placeholder = 'Account list unavailable';
    else placeholder = 'No accounts yet';
  }

  return (
    <select name={name} defaultValue="" required disabled={disabled || !accounts.length}>
      <option value="">{placeholder}</option>
      {accounts.map(({ accountId, name }) => (
        <option key={accountId} value={accountId}>{name}</option>
      ))}
    </select>
  );
}
