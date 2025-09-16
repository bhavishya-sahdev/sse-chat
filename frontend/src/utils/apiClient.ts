import { Axios } from "axios";

export const apiClient = new Axios({
  baseURL: "http://localhost:8080/api",
  headers: {
    "Content-Type": "application/json",
  },
  transformRequest: (body) => JSON.stringify(body),
  transformResponse: (body) => JSON.parse(body),
  withCredentials: true,
});

apiClient.interceptors.response.use(
  function onFulfilled(response) {
    // Any status code that lie within the range of 2xx cause this function to trigger
    // Do something with response data
    return response;
  },
  function onRejected(error) {
    // Any status codes that falls outside the range of 2xx cause this function to trigger
    // Do something with response error
    console.log(error);
    return Promise.reject(error);
  }
);
