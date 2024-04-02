/* eslint-disable @typescript-eslint/no-misused-promises */
/* eslint-disable react/react-in-jsx-scope */

import { useState } from 'react'
import Axios, { type AxiosResponse } from 'axios'

interface ResponseData {
  message: string
}

export default function GetRequestButton (): JSX.Element {
  const [data, setData] = useState<ResponseData | null>(null)

  const handleClick = async (): Promise<void> => {
    try {
      const response: AxiosResponse<ResponseData> = await Axios.get('http://localhost:8080/hello')
      setData(response.data)
    } catch (error) {
      console.error(error)
    }
  }

  return (
        <div>
            <button onClick={handleClick}>Make GET request</button>
            <div>{(data != null) ? data.message : 'No data to be displayed right now'}</div>
        </div>
  )
}
