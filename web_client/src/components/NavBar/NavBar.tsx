import ThemeSelector from "@components/Theme/ThemeSelector";
import Logo from "@components/common/Logo/Logo";
import { Nav, NavItem } from "./NavBar.styled"

export const Navbar = () => {
    return (
        <Nav>
            <NavItem >
                <Logo />
            </NavItem>
            <NavItem>
                <ThemeSelector />
            </NavItem>
        </Nav>
    );
};
