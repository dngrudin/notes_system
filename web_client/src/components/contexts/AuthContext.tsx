import React, { useState, useContext, useEffect, useMemo, useCallback } from 'react';
import { authApiClient } from '@lib/auth';
import { notesApiClient } from '@lib/api';
import User from '@app-types/User';

interface AuthContextProps {
  user: User | null;
  isAuthenticated: boolean;
  login: (email: string, password: string) => Promise<boolean>;
  logout: () => void;
}

const AuthContext = React.createContext<AuthContextProps>({
  user: null,
  isAuthenticated: false,
  login: () => { return Promise.reject(); },
  logout: () => { },
});

export const useAuth = () => {
  return useContext(AuthContext);
};

export const AuthProvider = ({ children }: React.PropsWithChildren) => {
  const [user, setUser] = useState<User | null>(null);
  const [loading, setLoading] = useState<boolean>(true);

  const logout = useCallback((): void => {
    authApiClient.logout();
    notesApiClient.clearAccessToken();
    setUser(null);
  }, [setUser]);

  const getUserInfo = useCallback(async (): Promise<void> => {
    try {
      const user = await authApiClient.getUserInfo();
      setUser(user);
    } catch (error: unknown) {
      logout();
      return Promise.reject(error);
    }
  }, [setUser, logout]);

  const login = useCallback(async (email: string, password: string): Promise<boolean> => {
    try {
      const accessToken = await authApiClient.login(email, password);
      notesApiClient.setAccessToken(accessToken);
      await getUserInfo();
      return true;
    } catch (error: unknown) {
      return false;
    }
  }, [getUserInfo]);

  useEffect(() => {
    const token = authApiClient.getAccessToken();
    if (token) {
      (async () => {
        try {
          await getUserInfo();
        } catch (error: unknown) { }
      })();
    }

    setLoading(false);
  }, [getUserInfo]);

  const contextValue = useMemo(
    () => ({
      user,
      isAuthenticated: !!user,
      login,
      logout,
    }),
    [user, login, logout]
  );

  return (
    <AuthContext.Provider value={contextValue}>
      {!loading && children}
    </AuthContext.Provider>
  );
};