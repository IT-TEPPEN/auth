import axios, { AxiosRequestConfig, AxiosResponse } from "axios";

export function getRequest<ResponseType, RequestData = unknown>(
  url: string,
  config?: AxiosRequestConfig<RequestData>
): Promise<AxiosResponse<ResponseType>> {
  return axios.get<ResponseType, AxiosResponse<ResponseType>, RequestData>(
    url,
    config
  );
}

export function postRequest<ResponseData, RequestBody>(
  url: string,
  data?: RequestBody,
  config?: AxiosRequestConfig<RequestBody>
): Promise<AxiosResponse<ResponseData>> {
  return axios.post<ResponseData, AxiosResponse<ResponseData>, RequestBody>(
    url,
    data,
    config
  );
}

export function putRequest<ResponseData, RequestBody>(
  url: string,
  data?: RequestBody,
  config?: AxiosRequestConfig<RequestBody>
): Promise<AxiosResponse<ResponseData>> {
  return axios.put<ResponseData, AxiosResponse<ResponseData>, RequestBody>(
    url,
    data,
    config
  );
}

export function patchRequest<ResponseData, RequestBody>(
  url: string,
  data?: RequestBody,
  config?: AxiosRequestConfig<RequestBody>
): Promise<AxiosResponse<ResponseData>> {
  return axios.patch<ResponseData, AxiosResponse<ResponseData>, RequestBody>(
    url,
    data,
    config
  );
}

export function deleteRequest<ResponseData = null, RequestData = unknown>(
  url: string,
  config?: AxiosRequestConfig<RequestData>
): Promise<AxiosResponse<ResponseData>> {
  return axios.delete<ResponseData, AxiosResponse<ResponseData>, RequestData>(
    url,
    config
  );
}
