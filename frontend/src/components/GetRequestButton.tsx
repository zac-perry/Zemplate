import { useState } from "react";
import Axios, { AxiosResponse } from "axios";

interface ResponseData {
    message: string;
  }
  
export default function GetRequestButton(): JSX.Element {
    const [data, setData] = useState<ResponseData | null>(null);

    const handleClick = async (): Promise<void> => {
        try {
            const response: AxiosResponse<ResponseData> = await Axios.get("http://localhost:8080/");
            setData(response.data);
        } catch (error) {
            console.error(error);
        }
    };

    return (
        <div>
            <button onClick={handleClick}>Make GET request</button>
            <div>{data ? data.message : "No data to be displayed right now"}</div>
        </div>
    );
}
