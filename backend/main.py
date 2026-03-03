from contextlib import asynccontextmanager

import httpx
from fastapi import FastAPI, HTTPException
from fastapi.middleware.cors import CORSMiddleware
from fastapi.responses import RedirectResponse
from pydantic import BaseModel
from starlette import status as httpstatus

async_client: httpx.AsyncClient


@asynccontextmanager
async def lifespan(app: FastAPI):
    global async_client
    async_client = httpx.AsyncClient(base_url="http://shortener:8080")
    yield
    await async_client.aclose()


app = FastAPI(lifespan=lifespan)

# Behold, the database!
db = {"abc123": "https://example.com"}

origins = ["http://localhost:3000"]

app.add_middleware(
    CORSMiddleware,
    allow_origins=origins,
    allow_credentials=True,
    allow_methods=["*"],
    allow_headers=["*"],
)


class URLRequest(BaseModel):
    url: str


@app.post("/api/shorten", status_code=httpstatus.HTTP_201_CREATED)
async def shorten_url(request: URLRequest):
    try:
        response = await async_client.post("/api/shorten", json=request.model_dump())
        response.raise_for_status()
        resp_data = response.json()
        return {"short_code": resp_data.get("shortCode"),
                "short_url": resp_data.get("shortUrl"),
                "original_url": resp_data.get("originalUrl")}
    except httpx.HTTPStatusError as ex:
        print(ex)
        raise HTTPException(status_code=ex.response.status_code,
                            detail=ex.response.json())
    except httpx.RequestError as ex:
        print(ex)
        raise HTTPException(status_code=httpstatus.HTTP_502_BAD_GATEWAY,
                            detail={"error": f"Shortener service request error: {ex}"})


@app.get("/{short_code}")
async def redirect(short_code: str):
    response = await async_client.get(f"/{short_code}")
    if response.status_code != 302:
        raise HTTPException(status_code=404,
                            detail=response.json() if response.content else {"error": "Short code not found"})

    original_url = response.json().get("url")
    if original_url:
        return RedirectResponse(url=original_url)
    else:
        raise HTTPException(status_code=500,
                            detail=response.json() if response.content else {"error": "error retrieving original URL"})
