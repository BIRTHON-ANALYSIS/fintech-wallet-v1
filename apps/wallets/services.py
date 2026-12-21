
from django.core.exceptions import ValidationError

from .go_client import FinancialEngineClient
from .models import WalletProvisioning


def transfer_between_wallets(
    user,
    recipient_user_id,
    amount_minor,
    currency,
    idempotency_key,
    description="",
):
    currency = currency.upper()

    if amount_minor <= 0:
        raise ValidationError("Transfer amount must be greater than zero.")

    if str(user.pk) == str(recipient_user_id):
        raise ValidationError("You cannot transfer money to yourself.")

    if not idempotency_key:
        raise ValidationError("An idempotency key is required.")

    sender_wallet = WalletProvisioning.objects.filter(
        user=user,
        currency=currency,
        status=WalletProvisioning.Status.ACTIVE,
    ).first()

    if not sender_wallet or not sender_wallet.go_wallet_id:
        raise ValidationError("Your active wallet was not found.")

    recipient_wallet = WalletProvisioning.objects.filter(
        user_id=recipient_user_id,
        currency=currency,
        status=WalletProvisioning.Status.ACTIVE,
    ).first()

    if not recipient_wallet or not recipient_wallet.go_wallet_id:
        raise ValidationError(
            "The recipient does not have an active wallet "
            "in this currency."
        )

    client = FinancialEngineClient()

    return client.transfer(
        source_wallet_id=sender_wallet.go_wallet_id,
        destination_wallet_id=recipient_wallet.go_wallet_id,
        amount_minor=amount_minor,
        currency=currency,
        idempotency_key=idempotency_key,
        description=description,
    )


def get_wallet_transactions(
    user,
    currency="NGN",
    page_size=20,
    status=None,
    transaction_type=None,
    cursor=None,
    date_from=None,
    date_to=None,
):
    wallet = WalletProvisioning.objects.filter(
        user=user,
        currency=currency.upper(),
        status=WalletProvisioning.Status.ACTIVE,
    ).first()

    if not wallet or not wallet.go_wallet_id:
        raise ValidationError("Active wallet not found.")

    client = FinancialEngineClient()

    return client.get_transactions(
        wallet_id=wallet.go_wallet_id,
        page_size=page_size,
        status=status,
        transaction_type=transaction_type,
        cursor=cursor,
        date_from=date_from,
        date_to=date_to,
    )
