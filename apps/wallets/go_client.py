
import json
from urllib.error import HTTPError, URLError
from urllib.request import Request, urlopen

from django.conf import settings


class FinancialEngineError(Exception):
    """Raised when communication with Go fails."""


class FinancialEngineClient:

    def __init__(self):

        self.base_url = settings.FINANCIAL_ENGINE_BASE_URL

        self.service_token = (
            settings.FINANCIAL_ENGINE_SERVICE_TOKEN
        )

        if not self.service_token:
            raise FinancialEngineError(
                "Financial engine service token is not configured."
            )

    def _request(self, method, path, payload=None):

        url = f"{self.base_url}{path}"

        headers = {
            "Content-Type": "application/json",
            "Accept": "application/json",
            "Authorization": f"Bearer {self.service_token}",
        }

        body = None

        if payload is not None:
            body = json.dumps(payload).encode("utf-8")

        request = Request(
            url=url,
            data=body,
            headers=headers,
            method=method,
        )

        try:

            with urlopen(request, timeout=5) as response:

                response_body = (
                    response.read().decode("utf-8")
                )

                if not response_body:
                    return {}

                return json.loads(response_body)

        except HTTPError as exc:

            error_body = exc.read().decode(
                "utf-8",
                errors="replace",
            )

            raise FinancialEngineError(
                f"Go returned HTTP {exc.code}: "
                f"{error_body[:300]}"
            ) from exc

        except URLError as exc:

            raise FinancialEngineError(
                "Could not connect to the Go financial engine."
            ) from exc

        except (TimeoutError, OSError) as exc:

            raise FinancialEngineError(
                "Connection to the Go financial engine failed."
            ) from exc

        except json.JSONDecodeError as exc:

            raise FinancialEngineError(
                "Go returned an invalid JSON response."
            ) from exc

    def create_wallet(self, user_id, currency):
        return self._request(
            method="POST",
            path="/internal/v1/wallets",
            payload={
                "user_id": str(user_id),
                "currency": currency,
            },
        )   
   
   
def transfer(
    self,
    source_wallet_id,
    destination_wallet_id,
    amount,
    currency,
    idempotency_key,
):
    payload = {
        "source_wallet_id": str(source_wallet_id),
        "destination_wallet_id": str(destination_wallet_id),
        "amount": amount,
        "currency": currency.upper(),
    }

    headers = {
        "Idempotency-Key": idempotency_key,
    }

    return self._request(
        "POST",
        "/transfers/",
        json=payload,
        headers=headers,
    )
    return self._request(
            method="POST",
            path="/internal/v1/wallets",
            payload={
                "user_id": str(user_id),
                "currency": currency,
            },
        )


def get_transactions(
    self,
    wallet_id,
    page=1,
    page_size=20,
    status=None,
    transaction_type=None,
):
    params = {
        "page": page,
        "page_size": page_size,
    }

    if status:
        params["status"] = status

    if transaction_type:
        params["type"] = transaction_type

    return self._request(
        "GET",
        f"/wallets/{wallet_id}/transactions/",
        params=params,
    )


def preview_exchange(
    self,
    from_currency,
    to_currency,
    amount_minor,
):
    return self._request(
        method="POST",
        path="/internal/v1/exchange/preview",
        payload={
            "from_currency": from_currency,
            "to_currency": to_currency,
            "amount_minor": amount_minor,
        },
    )