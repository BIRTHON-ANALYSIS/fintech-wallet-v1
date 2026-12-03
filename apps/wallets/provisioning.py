
import logging

from django.db import IntegrityError

from .go_client import (
    FinancialEngineClient,
    FinancialEngineError,
)

from .models import WalletProvisioning


logger = logging.getLogger(__name__)


def provision_wallet_for_user(user, currency="NGN"):

    currency = currency.upper()

    allowed_currencies = {
        choice[0]
        for choice in WalletProvisioning.Currency.choices
    }

    if currency not in allowed_currencies:
        raise ValueError("Unsupported wallet currency.")

    try:

        record, created = WalletProvisioning.objects.get_or_create(
            user=user,
            currency=currency,
            defaults={
                "status": WalletProvisioning.Status.PENDING,
            },
        )

    except IntegrityError:

        record = WalletProvisioning.objects.get(
            user=user,
            currency=currency,
        )

    # Do not create another wallet if one is already linked.
    if record.status == WalletProvisioning.Status.ACTIVE:
        return record

    try:

        client = FinancialEngineClient()

        response = client.create_wallet(
            user_id=user.pk,
            currency=currency,
        )

        # Go may return {"wallet": {...}} or the wallet directly.
        wallet_data = response.get("wallet", response)

        go_wallet_id = (
            wallet_data.get("id")
            or wallet_data.get("wallet_id")
        )

        if not go_wallet_id:
            raise FinancialEngineError(
                "Go did not return a wallet ID."
            )

        returned_currency = wallet_data.get("currency")

        if returned_currency and returned_currency != currency:
            raise FinancialEngineError(
                "Go returned an unexpected wallet currency."
            )

        record.go_wallet_id = str(go_wallet_id)

        record.status = WalletProvisioning.Status.ACTIVE

        record.last_error = ""

        record.save(
            update_fields=[
                "go_wallet_id",
                "status",
                "last_error",
                "updated_at",
            ]
        )

        return record

    except FinancialEngineError as exc:

        record.status = WalletProvisioning.Status.FAILED

        record.last_error = str(exc)[:500]

        record.save(
            update_fields=[
                "status",
                "last_error",
                "updated_at",
            ]
        )

        logger.warning(
            "Wallet provisioning failed for user %s: %s",
            user.pk,
            exc,
        )

        return record
