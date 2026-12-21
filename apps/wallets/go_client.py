
import json
from urllib.error import HTTPError, URLError
from urllib.parse import urlencode
from urllib.request import Request, urlopen

from django.conf import settings


class FinancialEngineError(Exception):
    def __init__(self, message, status_code=None):
        super().__init__(message)
        self.status_code = status_code


class FinancialEngineClient:
    def __init__(self):
        self.base_url = settings.FINANCIAL_ENGINE_BASE_URL.rstrip("/")
        self.service_token = settings.FINANCIAL_ENGINE_SERVICE_TOKEN
        self.timeout = getattr(
            settings,
            "FINANCIAL_ENGINE_TIMEOUT",
            10,
        )

        if not self.service_token:
            raise FinancialEngineError(
                "Financial engine service token is not configured."
            )

    def _request(
        self,
        method,
        path,
        payload=None,
        params=None,
        idempotency_key=None,
    ):
        url = f"{self.base_url}{path}"

        if params:
            query = urlencode(params)
            url = f"{url}?{query}"

        headers = {
            "Content-Type": "application/json",
            "Accept": "application/json",
            "Authorization": f"Bearer {self.service_token}",
        }

        if idempotency_key:
            headers["Idempotency-Key"] = idempotency_key

        body = None
        if payload is not None:
            body = json.dumps(payload).encode("utf-8")

        request = Request(
            url=url,
            data=body,
            headers=headers,
            method=method.upper(),
        )

        try:
            with urlopen(request, timeout=self.timeout) as response:
                response_body = response.read().decode("utf-8")

                if not response_body:
                    return {}

                return json.loads(response_body)

        except HTTPError as exc:
            raise FinancialEngineError(
                f"Financial engine returned HTTP {exc.code}.",
                status_code=exc.code,
            ) from exc

        except (URLError, TimeoutError, OSError) as exc:
            raise FinancialEngineError(
                "Could not connect to the financial engine."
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
                "currency": currency.upper(),
            },
        )

    def transfer(
        self,
        source_wallet_id,
        destination_wallet_id,
        amount_minor,
        currency,
        idempotency_key,
        description="",
    ):
        return self._request(
            method="POST",
            path="/internal/v1/transfers",
            payload={
                "source_wallet_id": str(source_wallet_id),
                "destination_wallet_id": str(destination_wallet_id),
                "amount_minor": amount_minor,
                "currency": currency.upper(),
                "idempotency_key": idempotency_key,
                "description": description,
            },
            idempotency_key=idempotency_key,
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
                "from_currency": from_currency.upper(),
                "to_currency": to_currency.upper(),
                "amount_minor": amount_minor,
            },
        )

    def get_transactions(
        self,
        wallet_id,
        page_size=20,
        status=None,
        transaction_type=None,
        cursor=None,
        date_from=None,
        date_to=None,
    ):
        params = {
            "limit": page_size,
        }

        if status:
            params["status"] = status

        if transaction_type:
            params["type"] = transaction_type

        if cursor:
            params["cursor"] = cursor

        if date_from:
            params["from"] = date_from

        if date_to:
            params["to"] = date_to

        return self._request(
            method="GET",
            path=(
                f"/internal/v1/wallets/{wallet_id}/transactions"
            ),
            params=params,
        )
