import { useState } from 'react';
import { Navigate, useNavigate } from 'react-router-dom';
import { useAuth } from '../contexts/AuthContext';
import { LoginContainer, LoginFormContainer, LoginTitle } from './Login.styled';
import { rootPage } from '@lib/paths';
import LoginForm from './LoginForm';

const Login = () => {
  const { isAuthenticated, login } = useAuth();
  const navigate = useNavigate();
  const [isLoading, setIsLoading] = useState(false);
  const [generalError, setGeneralError] = useState<string | undefined>();

  if (isAuthenticated) {
    return <Navigate to={rootPage} replace />;
  }

  const handleLogin = async (email: string, password: string) => {
    setIsLoading(true);
    setGeneralError(undefined);

    try {
      const loginSuccessful = await login(email, password);
      if (loginSuccessful) {
        navigate(rootPage, { replace: true });
      } else {
        setGeneralError('Incorrect email or password');
      }
    } catch (error: unknown) {
      setGeneralError('There was an error connecting to the server');
      console.error('Login error:', error);
    } finally {
      setIsLoading(false);
    }
  };

  return (
    <LoginContainer>
      <LoginFormContainer>
        <LoginTitle>Login</LoginTitle>
        <LoginForm
          onSubmit={handleLogin}
          isLoading={isLoading}
          generalError={generalError}
        />
      </LoginFormContainer>
    </LoginContainer>
  );
};

export default Login;