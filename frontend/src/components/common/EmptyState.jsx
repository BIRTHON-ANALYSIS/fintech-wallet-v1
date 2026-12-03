function EmptyState({
  title = "Nothing to display",
  description = "There is no information available yet.",
}) {
  return (
    <div className="rounded-xl border border-dashed border-slate-300 p-10 text-center">
      <h3 className="font-semibold text-slate-800">{title}</h3>

      <p className="mt-2 text-sm text-slate-500">
        {description}
      </p>
    </div>
  );
}

export default EmptyState;