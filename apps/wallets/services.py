from decimal import Decimal
from uuid import uuid4
from django.db import transaction
from .models import Wallet, Transaction


class WalletService:
    @staticmethod
    @transaction.atomic     

    def deposit(wallet: id, amount: Decimal) -> Transaction:

        wallet = Wallet.objects.select_for_update().get(id=wallet)
        amount = Decimal(amount)

        if amount <= 0:
            raise ValueError ("Deposit amount must be greater than zero.")

        if wallet.status != Wallet.Status.ACTIVE:
            raise ValueError ("Wallet is not active.")

        wallet.balance += amount
        wallet.save(update_fields=["balance", "updated_at"])

        transaction_record = Transaction.objects.create(
            wallet=wallet,
            transaction_type=Transaction.TransactionType.DEPOSIT,
            amount=amount,
            currency=wallet.currency,
            status=Transaction.Status.SUCCESS,
            reference=f"DEP-{uuid4().hex}",
            description="Wallet deposit",
        )

        return transaction_record


from django.core.exceptions import ValidationError

from .models import WalletProvisioning
from .go_client import (
    FinancialEngineClient,
    FinancialEngineError,
)


def transfer_between_wallets(
    user,
    recipient_user_id,
    amount,
    currency,
    idempotency_key,
):
    currency = currency.upper()

    if amount <= 0:
        raise ValidationError("Amount must be greater than zero.")

    sender_wallet = WalletProvisioning.objects.filter(
        user=user,
        currency=currency,
        status=WalletProvisioning.Status.ACTIVE,
    ).first()

    if not sender_wallet:
        raise ValidationError("Sender wallet not found.")

    recipient_wallet = WalletProvisioning.objects.filter(
        user_id=recipient_user_id,
        currency=currency,
        status=WalletProvisioning.Status.ACTIVE,
    ).first()

    if not recipient_wallet:
        raise ValidationError("Recipient wallet not found.")

    if sender_wallet.user_id == recipient_wallet.user_id:
        raise ValidationError("Cannot transfer to your own wallet.")

    client = FinancialEngineClient()

    return client.transfer(
        source_wallet_id=sender_wallet.go_wallet_id,
        destination_wallet_id=recipient_wallet.go_wallet_id,
        amount=amount,
        currency=currency,
        idempotency_key=idempotency_key,
    )


from django.core.exceptions import ValidationError

from .models import WalletProvisioning
from .go_client import (
    FinancialEngineClient,
    FinancialEngineError,
)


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
        raise ValidationError(
            "Transfer amount must be greater than zero."
        )

    if str(user.pk) == str(recipient_user_id):
        raise ValidationError(
            "You cannot transfer money to yourself."
        )

    if not idempotency_key:
        raise ValidationError(
            "An idempotency key is required."
        )

    sender_wallet = WalletProvisioning.objects.filter(
        user=user,
        currency=currency,
        status=WalletProvisioning.Status.ACTIVE,
    ).first()

    if not sender_wallet or not sender_wallet.go_wallet_id:
        raise ValidationError(
            "Your active wallet was not found."
        )

    recipient_wallet = WalletProvisioning.objects.filter(
        user_id=recipient_user_id,
        currency=currency,
        status=WalletProvisioning.Status.ACTIVE,
    ).first()

    if not recipient_wallet or not recipient_wallet.go_wallet_id:
        raise ValidationError(
            "The recipient does not have an active wallet in this currency."
        )

    try:
        client = FinancialEngineClient()

        return client.transfer(
            source_wallet_id=sender_wallet.go_wallet_id,
            destination_wallet_id=recipient_wallet.go_wallet_id,
            amount_minor=amount_minor,
            currency=currency,
            idempotency_key=idempotency_key,
            description=description,
        )

    except FinancialEngineError:
        raise




    
def get_wallet_transactions(
    user,
    currency="NGN",
    page=1,
    page_size=20,
    status=None,
    transaction_type=None,
):
    wallet = WalletProvisioning.objects.filter(
        user=user,
        currency=currency.upper(),
        status=WalletProvisioning.Status.ACTIVE,
    ).first()

    if not wallet:
        raise ValidationError("Active wallet not found.")

    client = FinancialEngineClient()

    return client.get_transactions(
        wallet_id=wallet.go_wallet_id,
        page=page,
        page_size=page_size,
        status=status,
        transaction_type=transaction_type,
    )