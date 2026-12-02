import { useState } from 'react';

export default function CreateAccountForm({ onCreated }) {
    const [submitting, setSubmitting] = useState(false);
    const [result, setResult] = useState(null);

    async function handleSubmit(event) {
        event.preventDefault();
        if (submitting) return;

        const form = event.currentTarget;
        const name = new FormData(form).get('name').trim();
        if (!name) {
            setResult({ error: 'Enter a non-blank account name.' });
            return;
        }

        setSubmitting(true);
        setResult(null);
        try {
            const response = await fetch('/api/accounts', {
                method: 'PUT',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ name }),
            });
            const body = await response.json().catch(() => null);

            if (!response.ok) {
                setResult({ error: body?.err || `Could not create the account (HTTP ${response.status}).` });
            } else if (typeof body?.ok?.accountId === 'string' && body.ok.accountId) {
                setResult({ accountId: body.ok.accountId });
                form.reset();
                onCreated();
            } else {
                setResult({ error: 'The service did not return an account ID.' });
            }
        } catch {
            setResult({ error: 'Could not reach the wallet service. Check that it is running.' });
        } finally {
            setSubmitting(false);
        }
    }

    return (
        <form aria-labelledby="create-heading" onSubmit={handleSubmit}>
            <h2 id="create-heading">Create account</h2>
            <label>
                Account name
                <input name="name" required readOnly={submitting} />
            </label>
            <button type="submit" disabled={submitting}>
                {submitting ? 'Creating…' : 'Create account'}
            </button>
            <div role="status">
                {result?.error || (result?.accountId && 'Account created.')}
            </div>
            {result?.accountId && (
                <label>
                    New account ID
                    <input value={result.accountId} readOnly />
                </label>
            )}
        </form>
    );
}
