import Button from '@components/common/Button/Button.styled';
import Form from '@components/common/Form/Form.styled';
import Input from '@components/common/Input/Input';
import LoadingSpinner from '@components/common/LoadingSpinner/LoadingSpinner.styled';
import React, { useState, ChangeEvent, FormEvent } from 'react';
import { LoginGeneralError } from './Login.styled';

interface LoginFormProps {
  onSubmit: (email: string, password: string) => Promise<void>;
  isLoading: boolean;
  generalError?: string;
}

interface LoginFormData {
  email: string;
  password: string;
}

interface LoginErrors {
  email?: string;
  password?: string;
}

const LoginForm: React.FC<LoginFormProps> = ({ onSubmit, isLoading, generalError }) => {
  const [formData, setFormData] = useState<LoginFormData>({
    email: '',
    password: '',
  });

  const [errors, setErrors] = useState<LoginErrors>({});

  const validateField = (name: string, value: string): string | undefined => {
    switch (name) {
      case 'email':
        if (!value.trim()) return 'Email is required';
        if (!/^[^\s@]+@([^\s@]+\.)+[^\s@]+$/.test(value)) {
          return 'Please enter a valid email address (e.g., name@example.com)';
        }
        if (value.length > 100) return 'Email must not exceed 100 characters';
        return undefined;

      case 'password':
        if (!value) return 'Password is required';
        if (value.length < 8) return 'Password must be at least 8 characters long';
        if (value.length > 64) return 'Password must not exceed 64 characters';
        if (!/[A-Z]/.test(value)) {
          return 'Password must contain at least one uppercase letter';
        }
        if (!/[a-z]/.test(value)) {
          return 'Password must contain at least one lowercase letter';
        }
        if (!/[0-9]/.test(value)) {
          return 'Password must contain at least one number';
        }
        if (!/[!@#$%^&*(),.?":{}|<>]/.test(value)) {
          return 'Password must contain at least one special character (!@#$%^&*(),.?":{}|<>)';
        }
        return undefined;

      default:
        return undefined;
    }
  };

  const handleChange = (e: ChangeEvent<HTMLInputElement>) => {
    const { name, value } = e.target;
    setFormData(prev => ({ ...prev, [name]: value }));

    const error = validateField(name, value);
    setErrors(prev => ({ ...prev, [name]: error }));
  };

  const validateForm = (): boolean => {
    const newErrors: LoginErrors = {};

    const emailError = validateField('email', formData.email);
    const passwordError = validateField('password', formData.password);

    if (emailError) newErrors.email = emailError;
    if (passwordError) newErrors.password = passwordError;

    setErrors(newErrors);
    return Object.keys(newErrors).length === 0;
  };

  const handleSubmit = async (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();

    if (!validateForm()) return;

    await onSubmit(formData.email, formData.password);
  };

  return (
    <Form onSubmit={handleSubmit}>
      {generalError && <LoginGeneralError>{generalError}</LoginGeneralError>}

      <Input
        label="Email"
        name="email"
        value={formData.email}
        placeholder="Enter email"
        disabled={isLoading}
        onChange={handleChange}
        autoComplete="email"
        errorText={errors.email}
      />

      <Input
        label="Password"
        name="password"
        type="password"
        value={formData.password}
        placeholder="Enter password"
        disabled={isLoading}
        onChange={handleChange}
        autoComplete="email"
        errorText={errors.password}
      />

      <Button $variant="primary" type="submit" disabled={isLoading}>
        {isLoading ? (
          <>
            <LoadingSpinner />
            Signing in...
          </>
        ) : (
          'Sign in'
        )}
      </Button>
    </Form>
  );
};

export default LoginForm;