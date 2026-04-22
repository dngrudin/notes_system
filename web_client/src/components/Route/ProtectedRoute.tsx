import { useAuth } from '@components/contexts/AuthContext';
import { loginPage } from '@lib/paths';
import React from 'react';
import { Navigate, Outlet } from 'react-router-dom';


const ProtectedRoute = ({ children }: React.PropsWithChildren) => {
  const { isAuthenticated } = useAuth();

  if (!isAuthenticated) {
    return <Navigate to={loginPage} replace />;
  }

  return children ? <>{children}</> : <Outlet />;
};

export default ProtectedRoute;