function Topbar({ onMenuClick }) {
  return (
    <header className="h-20 bg-white border-b border-slate-200 px-4 sm:px-8 flex items-center justify-between">
      <div className="flex items-center gap-3">
        <button
          type="button"
          onClick={onMenuClick}
          aria-label="Open navigation"
          className="md:hidden p-2 rounded-lg hover:bg-slate-100"
        >
          <span className="text-xl">☰</span>
        </button>

        <div>
          <h2 className="text-lg sm:text-xl font-semibold">
            My Financial Dashboard
          </h2>

          <p className="text-xs sm:text-sm text-slate-500">
            Manage your finances.
          </p>
        </div>
      </div>

      <div className="w-10 h-10 rounded-full bg-blue-100 text-blue-700 flex items-center justify-center font-bold">
        U
      </div>
    </header>
  );
}

export default Topbar;