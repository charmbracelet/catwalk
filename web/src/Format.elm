module Format exposing (count, price, thinking, tokens)

import Data.Model exposing (Thinking(..))


tokens : Int -> String
tokens n =
    if n >= 1000000 then
        trimFloat (toFloat n / 1000000) ++ "M"

    else if n >= 1000 then
        trimFloat (toFloat n / 1000) ++ "K"

    else
        String.fromInt n


price : Float -> String
price n =
    "$" ++ trimFloat n


count : Int -> String
count n =
    String.fromInt n


thinking : Thinking -> String
thinking value =
    case value of
        Always ->
            "Always"

        Never ->
            "Never"

        Toggleable ->
            "Toggleable"

        Unknown label ->
            if String.isEmpty label then
                "Unknown"

            else
                label


trimFloat : Float -> String
trimFloat n =
    if n == 0 then
        "0"

    else if abs (n - toFloat (round n)) < 1.0e-9 then
        String.fromInt (round n)

    else
        let
            scaled =
                toFloat (round (n * 1000)) / 1000
        in
        String.fromFloat scaled
