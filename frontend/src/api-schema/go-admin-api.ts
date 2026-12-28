import {ContentType, HttpClient, RequestParams} from "./admin-api-schema.ts";

/**
 * Temporary hand-written contract for admin-api endpoints already migrated to Go (`cmd/http`).
 * Removed once the Go OpenAPI generator replaces the PHP one.
 */
export namespace GoAdminApi {
    export namespace AuthMeList {
        export type RequestParams = {};
        export type RequestQuery = {};
        export type RequestBody = never;
        export type RequestHeaders = {};
        export type ResponseBody = {
            data: {
                id: number;
                first_name: string;
                last_name: string | null;
                email: string;
                api_token: string;
            };
        };
    }

    export namespace AuthLoginCreate {
        export type RequestParams = {};
        export type RequestQuery = {};
        export type RequestBody = {
            email: string;
            password: string;
        };
        export type RequestHeaders = {};
        export type ResponseBody = AuthMeList.ResponseBody;
    }

    export namespace AuthLogoutCreate {
        export type RequestParams = {};
        export type RequestQuery = {};
        export type RequestBody = never;
        export type RequestHeaders = {};
        export type ResponseBody = void;
    }

    export namespace ServicesList {
        export type RequestParams = {};
        export type RequestQuery = {};
        export type RequestBody = never;
        export type RequestHeaders = {};
        export type ResponseBody = {
            data: {
                id: number;
                name: string;
            }[];
        };
    }

    export namespace ServicesCreate {
        export type RequestParams = {};
        export type RequestQuery = {};
        export type RequestBody = {
            name: string;
        };
        export type RequestHeaders = {};
        export type ResponseBody = {
            data: {
                id: number;
                name: string;
                unique_key: string;
                api_token: string;
                position: number;
                created_at: string;
            };
        };
    }

    export namespace ServicesPositionsPartialUpdate {
        export type RequestParams = {};
        export type RequestQuery = {};
        export type RequestBody = {
            ids: number[];
        };
        export type RequestHeaders = {};
        export type ResponseBody = any;
    }

    export namespace ServicesDetail {
        export type RequestParams = {
            id: number;
        };
        export type RequestQuery = {};
        export type RequestBody = never;
        export type RequestHeaders = {};
        export type ResponseBody = {
            data: {
                id: number;
                name: string;
                unique_key: string;
                api_token: string;
                position: number;
                created_at: string;
            };
        };
    }

    export namespace ServicesPartialUpdate {
        export type RequestParams = {
            id: number;
        };
        export type RequestQuery = {};
        export type RequestBody = {
            name: string;
        };
        export type RequestHeaders = {};
        export type ResponseBody = {
            data: {
                id: number;
                name: string;
                unique_key: string;
                api_token: string;
                position: number;
                created_at: string;
            };
        };
    }

    export namespace SettingsList {
        export type RequestParams = {};
        export type RequestQuery = {};
        export type RequestBody = never;
        export type RequestHeaders = {};
        export type ResponseBody = {
            data: {
                key: string;
                env_name: string;
                description: string;
                value: number;
                default_value: number;
                min: number;
                max: number;
                is_overridden: boolean;
                updated_at: string | null;
            }[];
        };
    }

    export namespace SettingsPartialUpdate {
        export type RequestParams = {
            key: string;
        };
        export type RequestQuery = {};
        export type RequestBody = {
            value: number;
        };
        export type RequestHeaders = {};
        export type ResponseBody = any;
    }

    export namespace SettingsDelete {
        export type RequestParams = {
            key: string;
        };
        export type RequestQuery = {};
        export type RequestBody = never;
        export type RequestHeaders = {};
        export type ResponseBody = any;
    }

    export namespace ToolsLinksList {
        export type RequestParams = {};
        export type RequestQuery = {};
        export type RequestBody = never;
        export type RequestHeaders = {};
        export type ResponseBody = {
            data: {
                name: string;
                url: string;
            }[];
        };
    }

    export namespace UsersList {
        export type RequestParams = {};
        export type RequestQuery = {};
        export type RequestBody = never;
        export type RequestHeaders = {};
        export type ResponseBody = {
            data: {
                id: number;
                first_name: string;
                last_name: string | null;
                email: string;
                created_at: string;
                updated_at: string;
            }[];
        };
    }

    export namespace UsersCreate {
        export type RequestParams = {};
        export type RequestQuery = {};
        export type RequestBody = {
            first_name: string;
            last_name?: string | null;
            email: string;
            password: string;
        };
        export type RequestHeaders = {};
        export type ResponseBody = {
            data: {
                id: number;
                first_name: string;
                last_name: string | null;
                email: string;
                created_at: string;
                updated_at: string;
            };
        };
    }

    export namespace UsersPartialUpdate {
        export type RequestParams = {
            id: number;
        };
        export type RequestQuery = {};
        export type RequestBody = {
            first_name: string;
            last_name?: string | null;
        };
        export type RequestHeaders = {};
        export type ResponseBody = {
            data: {
                id: number;
                first_name: string;
                last_name: string | null;
                email: string;
                created_at: string;
                updated_at: string;
            };
        };
    }
}

export function createGoAdminApi(client: HttpClient<unknown>) {
    return {
        authMeList: (params: RequestParams = {}) =>
            client.request<GoAdminApi.AuthMeList.ResponseBody, any>({
                path: `/admin-api/auth/me`,
                method: "GET",
                secure: true,
                format: "json",
                ...params,
            }),

        authLoginCreate: (
            data: GoAdminApi.AuthLoginCreate.RequestBody,
            params: RequestParams = {},
        ) =>
            client.request<GoAdminApi.AuthLoginCreate.ResponseBody, any>({
                path: `/admin-api/auth/login`,
                method: "POST",
                body: data,
                type: ContentType.Json,
                format: "json",
                ...params,
            }),

        authLogoutCreate: (params: RequestParams = {}) =>
            client.request<GoAdminApi.AuthLogoutCreate.ResponseBody, any>({
                path: `/admin-api/auth/logout`,
                method: "POST",
                secure: true,
                ...params,
            }),

        servicesList: (params: RequestParams = {}) =>
            client.request<GoAdminApi.ServicesList.ResponseBody, any>({
                path: `/admin-api/services`,
                method: "GET",
                secure: true,
                format: "json",
                ...params,
            }),

        servicesCreate: (
            data: GoAdminApi.ServicesCreate.RequestBody,
            params: RequestParams = {},
        ) =>
            client.request<GoAdminApi.ServicesCreate.ResponseBody, any>({
                path: `/admin-api/services`,
                method: "POST",
                body: data,
                secure: true,
                type: ContentType.Json,
                format: "json",
                ...params,
            }),

        servicesPositionsPartialUpdate: (
            data: GoAdminApi.ServicesPositionsPartialUpdate.RequestBody,
            params: RequestParams = {},
        ) =>
            client.request<GoAdminApi.ServicesPositionsPartialUpdate.ResponseBody, any>({
                path: `/admin-api/services/positions`,
                method: "PATCH",
                body: data,
                secure: true,
                type: ContentType.Json,
                format: "json",
                ...params,
            }),

        servicesDetail: (id: number, params: RequestParams = {}) =>
            client.request<GoAdminApi.ServicesDetail.ResponseBody, any>({
                path: `/admin-api/services/${id}`,
                method: "GET",
                secure: true,
                format: "json",
                ...params,
            }),

        servicesPartialUpdate: (
            id: number,
            data: GoAdminApi.ServicesPartialUpdate.RequestBody,
            params: RequestParams = {},
        ) =>
            client.request<GoAdminApi.ServicesPartialUpdate.ResponseBody, any>({
                path: `/admin-api/services/${id}`,
                method: "PATCH",
                body: data,
                secure: true,
                type: ContentType.Json,
                format: "json",
                ...params,
            }),

        settingsList: (params: RequestParams = {}) =>
            client.request<GoAdminApi.SettingsList.ResponseBody, any>({
                path: `/admin-api/settings`,
                method: "GET",
                secure: true,
                format: "json",
                ...params,
            }),

        settingsPartialUpdate: (
            key: string,
            data: GoAdminApi.SettingsPartialUpdate.RequestBody,
            params: RequestParams = {},
        ) =>
            client.request<GoAdminApi.SettingsPartialUpdate.ResponseBody, any>({
                path: `/admin-api/settings/${key}`,
                method: "PATCH",
                body: data,
                secure: true,
                type: ContentType.Json,
                format: "json",
                ...params,
            }),

        settingsDelete: (key: string, params: RequestParams = {}) =>
            client.request<GoAdminApi.SettingsDelete.ResponseBody, any>({
                path: `/admin-api/settings/${key}`,
                method: "DELETE",
                secure: true,
                format: "json",
                ...params,
            }),

        toolsLinksList: (params: RequestParams = {}) =>
            client.request<GoAdminApi.ToolsLinksList.ResponseBody, any>({
                path: `/admin-api/tools/links`,
                method: "GET",
                secure: true,
                format: "json",
                ...params,
            }),

        usersList: (params: RequestParams = {}) =>
            client.request<GoAdminApi.UsersList.ResponseBody, any>({
                path: `/admin-api/users`,
                method: "GET",
                secure: true,
                format: "json",
                ...params,
            }),

        usersCreate: (
            data: GoAdminApi.UsersCreate.RequestBody,
            params: RequestParams = {},
        ) =>
            client.request<GoAdminApi.UsersCreate.ResponseBody, any>({
                path: `/admin-api/users`,
                method: "POST",
                body: data,
                secure: true,
                type: ContentType.Json,
                format: "json",
                ...params,
            }),

        usersPartialUpdate: (
            id: number,
            data: GoAdminApi.UsersPartialUpdate.RequestBody,
            params: RequestParams = {},
        ) =>
            client.request<GoAdminApi.UsersPartialUpdate.ResponseBody, any>({
                path: `/admin-api/users/${id}`,
                method: "PATCH",
                body: data,
                secure: true,
                type: ContentType.Json,
                format: "json",
                ...params,
            }),
    };
}
