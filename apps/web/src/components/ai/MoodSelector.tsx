type MoodSelectorProps = {
  value: string;
  options: string[];
  disabled?: boolean;
  onChange: (value: string) => void;
};

export function MoodSelector({ value, options, disabled = false, onChange }: MoodSelectorProps) {
  return (
    <div className="flex flex-wrap gap-2">
      {options.map((option) => {
        const selected = value === option;

        return (
          <button
            key={option}
            type="button"
            disabled={disabled}
            onClick={() => onChange(selected ? "" : option)}
            className={`rounded-lg border px-3 py-2 text-sm font-medium transition ${
              selected
                ? "border-cyan-300 bg-cyan-300 text-slate-950"
                : "border-slate-700 bg-slate-950/60 text-slate-300 hover:border-slate-500 hover:bg-slate-900"
            }`}
          >
            {option}
          </button>
        );
      })}
    </div>
  );
}
