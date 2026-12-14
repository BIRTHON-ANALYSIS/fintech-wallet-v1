from rest_framework import serializers


class ExchangePreviewSerializer(serializers.Serializer):
    from_currency = serializers.ChoiceField(
        choices=["NGN", "USD", "EUR"]
    )

    to_currency = serializers.ChoiceField(
        choices=["NGN", "USD", "EUR"]
    )

    amount_minor = serializers.IntegerField(
        min_value=1
    )

    def validate(self, attrs):
        if attrs["from_currency"] == attrs["to_currency"]:
            # A same-currency preview is valid and has a rate of 1.
            return attrs

        return attrs