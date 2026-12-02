export async function readBalanceResponse(response) {
  try {
    return JSON.parse(await response.text(), (key, value, context) => {
      if (key !== 'balance' || typeof value !== 'number') return value;
      // Preserve the original decimal. Older browsers can only format
      // balances small enough for Number to distinguish hundredths.
      return context?.source ?? (value >= 0 && value < 2 ** 45 ? value.toFixed(2) : null);
    });
  } catch {
    return null;
  }
}
