
from rest_framework import serializers

from .models import WalletProvisioning


class WalletTransferSerializer(serializers.Serializer):
    recipient_user_id = serializers.CharField(
        max_length=100,
    )

    currency = serializers.ChoiceField(
        choices=WalletProvisioning.Currency.choices,
    )

    amount_minor = serializers.IntegerField(
        min_value=1,
    )

    description = serializers.CharField(
        max_length=250,
        required=False,
        allow_blank=True,
    )

    def validate_recipient_user_id(self, value):
        value = value.strip()

        if not value:
            raise serializers.ValidationError(
                "Recipient user ID is required."
            )

        return value

    def validate_currency(self, value):
        return value.upper()
