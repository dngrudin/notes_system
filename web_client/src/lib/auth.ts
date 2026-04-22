import axios, { AxiosInstance } from "axios";
import TokensPair from "@app-types/TokensPair";
import User from "@app-types/User";

class AuthApiClient {
    private axiosInstance: AxiosInstance;
    private isRefreshing = false;
    private refreshPromise: Promise<string> | null = null;

    constructor() {
        this.axiosInstance = axios.create({
            baseURL: `${process.env.REACT_APP_AUTH_SERVER_BASE_URL}/auth`,
            headers: {
                "Content-type": "application/json",
            },
        });
    }

    public getAccessToken(): string | null { return localStorage.getItem('access_token'); }

    public async refreshToken(): Promise<string> {
        if (this.refreshPromise) {
            return this.refreshPromise;
        }

        this.refreshPromise = (async (): Promise<string> => {
            try {
                const refreshToken = localStorage.getItem('refresh_token');
                const response = await this.axiosInstance.post<TokensPair>(`/refresh`,
                    { refresh_token: refreshToken }
                );

                const { access_token: newAccess, refresh_token: newRefresh } = response.data;
                localStorage.setItem('access_token', newAccess);
                localStorage.setItem('refresh_token', newRefresh);

                return newAccess;
            } catch (error: any) {
                console.error('Refresh token error:', error.message);

                this.clearTokens();
                return Promise.reject(error);
            } finally {
                this.refreshPromise = null;
            }
        })();

        return this.refreshPromise;
    }

    public async login(email: string, password: string): Promise<string> {
        try {
            const response = await this.axiosInstance.post<TokensPair>('/login', {
                email,
                password
            });
            const { access_token: access, refresh_token: refresh } = response.data;
            localStorage.setItem('access_token', access);
            localStorage.setItem('refresh_token', refresh);

            return access;
        } catch (error: any) {
            console.error('Login error:', error.message);
            return Promise.reject(error);
        }
    }

    public logout(): void {
        this.clearTokens();
    }

    public async getUserInfo(): Promise<User> {
        try {
            const accessToken = this.getAccessToken();
            if (!accessToken)
                return Promise.reject("The user is not authorized");

            const response = await this.axiosInstance.get<User>('/profile', {
                headers: {
                    'Authorization': `Bearer ${accessToken}`
                }
            });
            return response.data;
        } catch (error: any) {
            console.error('Error retrieving user data:', error.message);
            return Promise.reject(error);
        }
    }

    private clearTokens() {
        localStorage.removeItem('accessToken');
        localStorage.removeItem('refreshToken');
    }
}

export const authApiClient = new AuthApiClient();