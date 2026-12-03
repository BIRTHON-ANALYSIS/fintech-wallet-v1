function Card({ title, children, className = "" }) {
  return (
    <section
      className={`rounded-xl border border-slate-200 bg-white p-6 shadow-sm ${className}`}
    >
      {title && (
        <h2 className="mb-5 text-lg font-semibold text-slate-900">
          {title}
        </h2>
      )}

      {children}
    </section>
  );
}

export default Card;