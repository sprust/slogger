import {ContentType, HttpClient, RequestParams} from "./admin-api-schema.ts";

/**
 * Temporary hand-written contract for admin-api endpoints already migrated to Go (`cmd/http`).
 * Removed once the Go OpenAPI generator replaces the PHP one.
 */
export namespace GoAdminApi {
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
}

export function createGoAdminApi(client: HttpClient<unknown>) {
    return {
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
    };
}
