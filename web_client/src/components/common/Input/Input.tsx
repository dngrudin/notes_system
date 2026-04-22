import React, { useId } from 'react';
import { StyledInput, InputLabel, InputGroup, InputErrorMessage } from './Input.styled';

export interface InputProps extends
  React.InputHTMLAttributes<HTMLInputElement> {
  label?: React.ReactNode;
  errorText?: string;
}

const Input = React.forwardRef<HTMLInputElement, InputProps>((props, ref) => {
  const { label, errorText, ...rest } = props;

  const fieldId = useId();

  return (
    <InputGroup>
      {label && <InputLabel htmlFor={rest.id || fieldId}>{label}</InputLabel>}
      <StyledInput
        id={fieldId}
        ref={ref}
        {...rest}
      />
      {errorText && <InputErrorMessage>{errorText}</InputErrorMessage>}
    </InputGroup>
  );
});

export default Input;
