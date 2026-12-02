const amountPattern = '(?:[0-9]+(?:[.][0-9]{1,2})?|[.][0-9]{1,2})';
const validAmount = new RegExp(`^${amountPattern}$`);
export const amountHint = 'Enter a positive amount in rupees with up to two decimal places.';

export function serializeRupeeAmount(value) {
  if (!validAmount.test(value) || !/[1-9]/.test(value)) return null;
  // Normalize .50 and 001.25 into JSON number tokens without rounding.
  return value.replace(/^0+(?=[0-9])/, '').replace(/^[.]/, '0.');
}

export default function RupeeAmount({ readOnly }) {
  return (
    <label>
      Amount (₹)
      <input
        name="amount"
        inputMode="decimal"
        pattern={amountPattern}
        title={amountHint}
        required
        readOnly={readOnly}
      />
    </label>
  );
}
