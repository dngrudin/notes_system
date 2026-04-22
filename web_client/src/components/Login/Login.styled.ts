import styled from "styled-components"

export const LoginContainer = styled.div`
  display: flex;
  justify-content: center;
  align-items: center;
  min-height: 100vh;
  background: ${props => props.theme.colors.background.tertiary};
`;

export const LoginFormContainer = styled.div`
  width: 100%;
  max-width: 400px;
  margin: 0 1rem;
  border-radius: 4px;
  padding: 2rem;
  border: 1px solid ${props => props.theme.colors.border};
  background-color: ${props => props.theme.colors.background.primary};
`;

export const LoginTitle = styled.h2`
  text-align: center;
  color: ${props => props.theme.colors.text.primary};
  margin-bottom: 1.5rem;
  font-size: 1.8rem;
  font-weight: 600;
`;

export const LoginGeneralError = styled.div`
  background-color:${props => props.theme.colors.background.error};
  border-left: 4px solid ${props => props.theme.colors.status.error};
  padding: 0.75rem;
  border-radius: 4px;
  color: ${props => props.theme.colors.status.error};
  font-size: 0.9rem solid;
  font-weight: 600;
  margin-bottom: 1rem;
`;