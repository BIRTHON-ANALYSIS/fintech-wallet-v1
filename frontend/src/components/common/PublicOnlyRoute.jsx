import { Navigate, Outlet } from "react-router-dom";
import { useSelector } from "react-redux";

function PublicOnlyRoute() {
  const isAuthenticated = useSelector(
    (state) => state.auth.isAuthenticated
  );

  if (isAuthenticated) {
    return <Navigate to="/dashboard" replace />;
  }

  return <Outlet />;
}

export default PublicOnlyRoute;